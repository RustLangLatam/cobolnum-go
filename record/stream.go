package record

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/RustLangLatam/cobolnum-go/copybook"
)

var (
	// ErrFraming is returned for a stream that is not laid out as asked: a
	// bad RDW or BDW, a length that does not add up, a spanned record.
	ErrFraming = errors.New("record: bad record framing")
	// ErrTooLong is returned when a line is longer than the limit.
	ErrTooLong = errors.New("record: line too long")
)

// Reader reads records from a stream. Next returns the next record, or io.EOF
// at a clean end, and keeps returning io.EOF after it. The slice is valid until
// the next call. After any other error the reader is unusable: its position in
// the stream is undefined, and the caller must stop.
type Reader interface {
	Next() ([]byte, error)
}

// FixedReader reads RECFM F and FB records: a plain run of records of one
// length. It also reads IBM i flat files, which are the same bytes with no
// RDW or BDW.
type FixedReader struct {
	r       io.Reader
	buf     []byte
	lrecl   int
	err     error
	padLast bool
	padByte byte
}

// NewFixedReader reads records of lrecl bytes. A final partial record is an
// error wrapping io.ErrUnexpectedEOF; see PadLast. An lrecl below 1 or above
// copybook.MaxRecordSize makes every call of Next return an error wrapping
// ErrLength, and nothing is allocated for it.
func NewFixedReader(r io.Reader, lrecl int) *FixedReader {
	f := &FixedReader{r: r, lrecl: lrecl}
	if lrecl < 1 || lrecl > copybook.MaxRecordSize {
		f.err = fmt.Errorf("%w: record length %d outside 1 to %d", ErrLength, lrecl, copybook.MaxRecordSize)
	}
	return f
}

// PadLast makes a short final record acceptable: it is padded to the record
// length with b (usually a space). Some transfers trim the last record.
func (f *FixedReader) PadLast(b byte) *FixedReader { f.padLast, f.padByte = true, b; return f }

// Next implements Reader.
func (f *FixedReader) Next() ([]byte, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.buf == nil {
		f.buf = make([]byte, f.lrecl)
	}
	n, err := io.ReadFull(f.r, f.buf)
	switch {
	case err == nil:
		return f.buf, nil
	case err == io.EOF:
		return nil, io.EOF
	case err == io.ErrUnexpectedEOF && f.padLast:
		for i := n; i < len(f.buf); i++ {
			f.buf[i] = f.padByte
		}
		return f.buf, nil
	case err == io.ErrUnexpectedEOF:
		return nil, fmt.Errorf("%w: %d bytes left, record is %d", io.ErrUnexpectedEOF, n, len(f.buf))
	}
	return nil, err
}

// FixedWriter writes records of one length with no framing.
type FixedWriter struct {
	w     io.Writer
	lrecl int
}

// NewFixedWriter writes RECFM F or FB records of lrecl bytes.
func NewFixedWriter(w io.Writer, lrecl int) *FixedWriter { return &FixedWriter{w, lrecl} }

// Write writes one record, which must be exactly lrecl bytes.
func (f *FixedWriter) Write(rec []byte) error {
	if len(rec) != f.lrecl {
		return fmt.Errorf("%w: record is %d bytes, file is %d", ErrLength, len(rec), f.lrecl)
	}
	_, err := f.w.Write(rec)
	return err
}

// Limits of the V and VB formats.
const (
	// MaxVBRecord is the largest record data length: the RDW holds 16 bits
	// and counts its own 4 bytes.
	MaxVBRecord = 32767 - 4
	// MaxBlockSize is the largest block, BDW included. The length of a BDW is
	// 15 bits: a set top bit marks an extended or spanned block, which is not
	// supported, so the writer refuses a larger block size and the reader
	// refuses such a block (ADR-026).
	MaxBlockSize = 32767
	// DefaultBlockSize is the block size VBWriter uses when none is given.
	DefaultBlockSize = 32760
)

// VBOptions describe a RECFM V or VB stream.
type VBOptions struct {
	// Blocked says each block starts with a BDW (RECFM VB). Without it the
	// stream is RDW records only (RECFM V as most transfers deliver it).
	Blocked bool
	// BlockSize is the largest block the writer makes, BDW included. Zero
	// means DefaultBlockSize, and the largest is MaxBlockSize. A reader
	// accepts any block up to MaxBlockSize.
	BlockSize int
	// RecordsPerBlock, for a blocked writer, closes a block after that many
	// records. 1 writes RECFM V as the Programming Guide lays it out: a BDW
	// and an RDW in front of every record. Zero means as many as fit.
	RecordsPerBlock int
}

// VBReader reads V and VB streams (Programming Guide SC27-8714-03, "Layout of
// format-V records"). Both RDW and BDW are 4 bytes: a big-endian length that
// includes the 4 bytes, then two reserved bytes, which must be zero here. A spanned record or
// a block that does not add up is an ErrFraming.
type VBReader struct {
	r     *bufio.Reader
	opt   VBOptions
	block []byte // remaining records of the current block
	blk   []byte // buffer behind block, reused
	desc  [4]byte
	rec   []byte
}

// NewVBReader reads records written with an RDW (and BDW when opt.Blocked).
func NewVBReader(r io.Reader, opt VBOptions) *VBReader {
	return &VBReader{r: bufio.NewReader(r), opt: opt}
}

// readDescriptor reads a BDW or an RDW into scratch, which the reader owns so
// that the call does not allocate.
func readDescriptor(r io.Reader, scratch *[4]byte, what string) (int, error) {
	d := scratch
	if _, err := io.ReadFull(r, d[:]); err != nil {
		if err == io.EOF {
			return 0, io.EOF
		}
		return 0, fmt.Errorf("%w: truncated %s", ErrFraming, what)
	}
	n := int(d[0])<<8 | int(d[1])
	if d[0]&0x80 != 0 || d[2] != 0 || d[3] != 0 {
		return 0, fmt.Errorf("%w: %s %02X%02X%02X%02X is spanned or extended, which is not supported", ErrFraming, what, d[0], d[1], d[2], d[3])
	}
	if n < 4 {
		return 0, fmt.Errorf("%w: %s length %d is under 4", ErrFraming, what, n)
	}
	return n, nil
}

// Next implements Reader.
func (v *VBReader) Next() ([]byte, error) {
	if !v.opt.Blocked {
		n, err := readDescriptor(v.r, &v.desc, "RDW")
		if err != nil {
			return nil, err
		}
		return v.read(n - 4)
	}
	for len(v.block) == 0 {
		n, err := readDescriptor(v.r, &v.desc, "BDW")
		if err != nil {
			return nil, err
		}
		if cap(v.blk) < n-4 {
			v.blk = make([]byte, MaxBlockSize)
		}
		v.block = v.blk[:n-4]
		if _, err := io.ReadFull(v.r, v.block); err != nil {
			return nil, fmt.Errorf("%w: block of %d bytes is cut short", ErrFraming, n)
		}
	}
	if len(v.block) < 4 {
		return nil, fmt.Errorf("%w: %d bytes left in a block, too few for an RDW", ErrFraming, len(v.block))
	}
	n := int(v.block[0])<<8 | int(v.block[1])
	if v.block[0]&0x80 != 0 || v.block[2] != 0 || v.block[3] != 0 {
		return nil, fmt.Errorf("%w: spanned or extended RDW in a block", ErrFraming)
	}
	if n < 4 || n > len(v.block) {
		return nil, fmt.Errorf("%w: RDW length %d with %d bytes left in the block", ErrFraming, n, len(v.block))
	}
	rec := v.block[4:n:n]
	v.block = v.block[n:]
	return rec, nil
}

func (v *VBReader) read(n int) ([]byte, error) {
	if cap(v.rec) < n {
		v.rec = make([]byte, n)
	}
	v.rec = v.rec[:n]
	if _, err := io.ReadFull(v.r, v.rec); err != nil {
		return nil, fmt.Errorf("%w: record of %d bytes is cut short", ErrFraming, n)
	}
	return v.rec, nil
}

// VBWriter writes V and VB streams.
type VBWriter struct {
	w     io.Writer
	opt   VBOptions
	block bytes.Buffer
	count int
}

// NewVBWriter writes records with an RDW, grouped into blocks with a BDW when
// opt.Blocked. Close flushes the last block.
func NewVBWriter(w io.Writer, opt VBOptions) *VBWriter {
	if opt.BlockSize == 0 {
		opt.BlockSize = DefaultBlockSize
	}
	return &VBWriter{w: w, opt: opt}
}

// Write writes one record.
func (v *VBWriter) Write(rec []byte) error {
	if len(rec) > MaxVBRecord {
		return fmt.Errorf("%w: record of %d bytes, the RDW holds %d", ErrLength, len(rec), MaxVBRecord)
	}
	n := len(rec) + 4
	rdw := []byte{byte(n >> 8), byte(n), 0, 0}
	if !v.opt.Blocked {
		if _, err := v.w.Write(rdw); err != nil {
			return err
		}
		_, err := v.w.Write(rec)
		return err
	}
	if n+4 > v.opt.BlockSize || v.opt.BlockSize > MaxBlockSize {
		return fmt.Errorf("%w: record of %d bytes does not fit a block of %d", ErrLength, len(rec), v.opt.BlockSize)
	}
	if v.block.Len()+n+4 > v.opt.BlockSize || (v.opt.RecordsPerBlock > 0 && v.count >= v.opt.RecordsPerBlock) {
		if err := v.flush(); err != nil {
			return err
		}
	}
	v.block.Write(rdw)
	v.block.Write(rec)
	v.count++
	return nil
}

func (v *VBWriter) flush() error {
	if v.block.Len() == 0 {
		return nil
	}
	n := v.block.Len() + 4
	if _, err := v.w.Write([]byte{byte(n >> 8), byte(n), 0, 0}); err != nil {
		return err
	}
	_, err := v.w.Write(v.block.Bytes())
	v.block.Reset()
	v.count = 0
	return err
}

// Close writes the pending block. It does not close the underlying writer.
func (v *VBWriter) Close() error { return v.flush() }

// LineOptions describe a line sequential file.
type LineOptions struct {
	// Size, for a reader, pads each line with spaces to Size bytes or cuts it
	// there, as a LINE SEQUENTIAL read into a fixed record area does. Zero
	// returns lines as they are. A Size above copybook.MaxRecordSize makes
	// Next return an error wrapping ErrLength.
	Size int
	// MaxLine is the longest line a reader accepts; zero means 1 MiB.
	MaxLine int
	// Space is the pad byte; zero means ' '.
	Space byte
	// CRLF makes a writer end lines with CR LF.
	CRLF bool
	// KeepTrailingSpaces stops a writer from trimming trailing spaces, which
	// LINE SEQUENTIAL output does by default.
	KeepTrailingSpaces bool
}

// LineReader reads line sequential records: text lines ended by LF or CR LF.
// A last line with no end is returned; an empty file has no records.
type LineReader struct {
	r   *bufio.Reader
	opt LineOptions
	buf []byte
}

// NewLineReader reads lines from r.
func NewLineReader(r io.Reader, opt LineOptions) *LineReader {
	if opt.MaxLine == 0 {
		opt.MaxLine = 1 << 20
	}
	if opt.Space == 0 {
		opt.Space = ' '
	}
	return &LineReader{r: bufio.NewReader(r), opt: opt}
}

// Next implements Reader.
func (l *LineReader) Next() ([]byte, error) {
	if l.opt.Size < 0 || l.opt.Size > copybook.MaxRecordSize {
		return nil, fmt.Errorf("%w: line size %d outside 0 to %d", ErrLength, l.opt.Size, copybook.MaxRecordSize)
	}
	l.buf = l.buf[:0]
	for {
		chunk, err := l.r.ReadSlice('\n')
		l.buf = append(l.buf, chunk...)
		if len(l.buf) > l.opt.MaxLine+2 {
			return nil, ErrTooLong
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if err == io.EOF {
			if len(l.buf) == 0 {
				return nil, io.EOF
			}
		} else if err != nil {
			return nil, err
		}
		break
	}
	line := bytes.TrimSuffix(l.buf, []byte{'\n'})
	line = bytes.TrimSuffix(line, []byte{'\r'})
	if len(line) > l.opt.MaxLine {
		return nil, ErrTooLong
	}
	if n := l.opt.Size; n > 0 {
		return fit(line, n, false, []byte{l.opt.Space}), nil
	}
	return line, nil
}

// LineWriter writes line sequential records.
type LineWriter struct {
	w   io.Writer
	opt LineOptions
}

// NewLineWriter writes records as text lines.
func NewLineWriter(w io.Writer, opt LineOptions) *LineWriter {
	if opt.Space == 0 {
		opt.Space = ' '
	}
	return &LineWriter{w, opt}
}

// Write writes one record as a line. A record with an end-of-line byte in it
// is an error, since the file could not be read back.
func (l *LineWriter) Write(rec []byte) error {
	if bytes.IndexByte(rec, '\n') >= 0 {
		return fmt.Errorf("%w: a record holds a line feed", ErrFraming)
	}
	if !l.opt.KeepTrailingSpaces {
		rec = bytes.TrimRight(rec, string([]byte{l.opt.Space}))
	}
	end := []byte{'\n'}
	if l.opt.CRLF {
		end = []byte{'\r', '\n'}
	}
	out := make([]byte, 0, len(rec)+2)
	out = append(append(out, rec...), end...)
	_, err := l.w.Write(out)
	return err
}

// SchemaReader reads a file of records of a Schema that have no length field:
// an IBM i flat file, or any run of records, where a record with OCCURS
// DEPENDING ON gets its length from the counts inside it. The reader reads
// the bytes it needs for the first count, works out the length, then reads the
// rest.
type SchemaReader struct {
	r   *bufio.Reader
	s   *Schema
	buf []byte
}

// NewSchemaReader frames records with the layout of s.
func NewSchemaReader(r io.Reader, s *Schema) *SchemaReader {
	return &SchemaReader{r: bufio.NewReader(r), s: s}
}

// Next implements Reader.
func (sr *SchemaReader) Next() ([]byte, error) {
	need := sr.s.MinSize()
	if !sr.s.Variable() {
		need = sr.s.Size()
	}
	sr.buf = sr.buf[:0]
	for {
		if err := sr.fill(need); err != nil {
			return nil, err
		}
		n, known, err := sr.s.LengthFromPrefix(sr.buf)
		if err != nil {
			return nil, wrap(ErrFraming, err, "%s: %v", ErrFraming.Error(), err)
		}
		if known && n == len(sr.buf) {
			return sr.buf, nil
		}
		if known && n < len(sr.buf) {
			return nil, fmt.Errorf("%w: counts give %d bytes, %d already read", ErrFraming, n, len(sr.buf))
		}
		need = n
	}
}

func (sr *SchemaReader) fill(n int) error {
	old := len(sr.buf)
	if old >= n {
		return nil
	}
	if cap(sr.buf) < n {
		nb := make([]byte, old, n)
		copy(nb, sr.buf)
		sr.buf = nb
	}
	sr.buf = sr.buf[:n]
	m, err := io.ReadFull(sr.r, sr.buf[old:n])
	sr.buf = sr.buf[:old+m]
	if err == io.EOF && old == 0 {
		return io.EOF
	}
	if err != nil {
		return fmt.Errorf("%w: file ends inside a record (%d of %d bytes)", io.ErrUnexpectedEOF, len(sr.buf), n)
	}
	return nil
}
