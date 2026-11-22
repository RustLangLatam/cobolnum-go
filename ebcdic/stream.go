package ebcdic

import (
	"io"
	"unicode/utf8"
)

const chunk = 4096

type reader struct {
	cp  CodePage
	r   io.Reader
	in  []byte
	buf []byte // decoded bytes of the current chunk; its capacity is kept for reuse
	out []byte // the part of buf not yet handed to the caller
	err error
}

// NewReader returns a reader that decodes the EBCDIC stream r to UTF-8.
func NewReader(cp CodePage, r io.Reader) io.Reader {
	buf := make([]byte, 0, utf8.UTFMax*chunk)
	return &reader{cp: cp, r: r, in: make([]byte, chunk), buf: buf, out: buf}
}

// Read decodes the next chunk of the underlying stream into p.
func (d *reader) Read(p []byte) (int, error) {
	for {
		if len(d.out) > 0 {
			n := copy(p, d.out)
			d.out = d.out[n:]
			return n, nil
		}
		if d.err != nil {
			return 0, d.err
		}
		if len(p) == 0 {
			return 0, nil
		}
		var n int
		n, d.err = d.r.Read(d.in)
		if d.err == nil && n == 0 {
			continue
		}
		var err error
		if d.buf, err = d.cp.AppendDecode(d.buf[:0], d.in[:n]); err != nil {
			d.err = err
		}
		d.out = d.buf
	}
}

// Writer encodes UTF-8 written to it as EBCDIC on the underlying writer. A
// character split across two Write calls is held until it is complete.
type Writer struct {
	cp   CodePage
	w    io.Writer
	pend [utf8.UTFMax]byte
	np   int    // bytes held in pend
	off  int    // input bytes already encoded, for error offsets
	in   []byte // scratch: pend plus the new data
	out  []byte
	err  error
}

// NewWriter returns a Writer that encodes UTF-8 to w under cp's policy. Call
// Close after the last Write.
func NewWriter(cp CodePage, w io.Writer) *Writer {
	return &Writer{cp: cp, w: w}
}

// Write encodes p. After an error the Writer is unusable and returns it again.
func (w *Writer) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	if w.cp.p == nil {
		return 0, ErrInvalidCodePage
	}
	data := p
	if w.np > 0 {
		w.in = append(append(w.in[:0], w.pend[:w.np]...), p...)
		data, w.np = w.in, 0
	}
	cut := len(data)
	if !w.cp.p.raw {
		cut -= incompleteTail(data)
	}
	w.np = copy(w.pend[:], data[cut:])
	if err := w.flush(data[:cut]); err != nil {
		return 0, err
	}
	return len(p), nil
}

// Close encodes any held partial character (a truncated UTF-8 sequence) under
// the policy. It does not close the underlying writer.
func (w *Writer) Close() error {
	if w.err != nil || w.np == 0 {
		return w.err
	}
	held := w.pend[:w.np]
	w.np = 0
	return w.flush(held)
}

func (w *Writer) flush(data []byte) error {
	out, err := w.cp.appendEncodeBytes(w.out[:0], data, w.off)
	if err == nil {
		_, err = w.w.Write(out)
	}
	w.out = out[:0]
	if err != nil {
		w.err = err
		return err
	}
	w.off += len(data)
	return nil
}

// incompleteTail returns how many trailing bytes of b start a UTF-8 sequence
// that is not yet complete.
func incompleteTail(b []byte) int {
	for i := 1; i <= utf8.UTFMax-1 && i <= len(b); i++ {
		if utf8.RuneStart(b[len(b)-i]) {
			if utf8.FullRune(b[len(b)-i:]) {
				return 0
			}
			return i
		}
	}
	return 0
}
