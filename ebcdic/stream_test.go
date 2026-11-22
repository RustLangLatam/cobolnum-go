package ebcdic_test

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/RustLangLatam/cobolnum-go/ebcdic"
)

func TestReaderDecodes(t *testing.T) {
	cp := page(t, 1140)
	src := bytes.Repeat(all256(), 100)
	want, _ := cp.Decode(src)
	for name, wrap := range map[string]func(io.Reader) io.Reader{
		"plain":   func(r io.Reader) io.Reader { return r },
		"onebyte": iotest.OneByteReader,
		"dataerr": iotest.DataErrReader,
		"half":    iotest.HalfReader,
	} {
		got, err := io.ReadAll(ebcdic.NewReader(cp, wrap(bytes.NewReader(src))))
		if err != nil || string(got) != want {
			t.Errorf("%s: err %v, equal %v", name, err, string(got) == want)
		}
	}
	// A 1-byte destination still makes progress over 3-byte output.
	r := ebcdic.NewReader(cp, bytes.NewReader([]byte{0x9F}))
	buf := make([]byte, 1)
	var got []byte
	for {
		n, err := r.Read(buf)
		got = append(got, buf[:n]...)
		if err != nil {
			break
		}
	}
	if string(got) != "€" {
		t.Errorf("%q", got)
	}
}

func TestReaderPropagatesError(t *testing.T) {
	boom := errors.New("boom")
	r := ebcdic.NewReader(page(t, 37), io.MultiReader(bytes.NewReader([]byte{0xC1}), iotest.ErrReader(boom)))
	got, err := io.ReadAll(r)
	if string(got) != "A" || !errors.Is(err, boom) {
		t.Errorf("%q %v", got, err)
	}
}

func TestWriterEncodesSplitRunes(t *testing.T) {
	cp := page(t, 1140).Strict()
	text := strings.Repeat("price €5 café\n", 500)
	want, _ := cp.Encode(text)
	for _, chunk := range []int{1, 2, 3, 7, 1000} {
		var out bytes.Buffer
		w := ebcdic.NewWriter(cp, &out)
		for i := 0; i < len(text); i += chunk {
			j := i + chunk
			if j > len(text) {
				j = len(text)
			}
			n, err := w.Write([]byte(text[i:j]))
			if err != nil || n != j-i {
				t.Fatalf("chunk %d: %d %v", chunk, n, err)
			}
		}
		if err := w.Close(); err != nil || !bytes.Equal(out.Bytes(), want) {
			t.Errorf("chunk %d: %v", chunk, err)
		}
	}
}

func TestWriterErrors(t *testing.T) {
	// Strict: the offset counts the whole stream.
	var out bytes.Buffer
	w := ebcdic.NewWriter(page(t, 37).Strict(), &out)
	if _, err := w.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}
	_, err := w.Write([]byte("d€"))
	var ue *ebcdic.UnmappableError
	if !errors.As(err, &ue) || ue.Offset != 4 {
		t.Errorf("%v", err)
	}
	// Strict: a truncated sequence at Close is an error.
	w = ebcdic.NewWriter(page(t, 37).Strict(), &out)
	_, _ = w.Write([]byte("a\xE2\x82"))
	if err := w.Close(); !errors.As(err, &ue) || ue.Offset != 1 {
		t.Errorf("close: %v", err)
	}
	// Substitute: the truncated bytes become one substitute each.
	out.Reset()
	w = ebcdic.NewWriter(page(t, 37), &out)
	_, _ = w.Write([]byte("a\xE2\x82"))
	if err := w.Close(); err != nil || !bytes.Equal(out.Bytes(), []byte{0x81, 0x3F, 0x3F}) {
		t.Errorf("%#v %v", out.Bytes(), err)
	}
	// The underlying writer's error comes back.
	boom := errors.New("boom")
	w = ebcdic.NewWriter(page(t, 37), errWriter{boom})
	if _, err := w.Write([]byte("a")); !errors.Is(err, boom) {
		t.Errorf("%v", err)
	}
}

type errWriter struct{ err error }

func (e errWriter) Write([]byte) (int, error) { return 0, e.err }

func TestPassThroughStreams(t *testing.T) {
	cp := page(t, 65535)
	in := []byte{0xE2, 0x82, 0xFF, 0x00}
	var out bytes.Buffer
	w := ebcdic.NewWriter(cp, &out)
	_, _ = w.Write(in[:2])
	_, _ = w.Write(in[2:])
	if err := w.Close(); err != nil || !bytes.Equal(out.Bytes(), in) {
		t.Errorf("%#v %v", out.Bytes(), err)
	}
	got, _ := io.ReadAll(ebcdic.NewReader(cp, bytes.NewReader(in)))
	if !bytes.Equal(got, in) {
		t.Error("reader")
	}
}

// Review LOW: the reader dropped the front of its output buffer on every drain,
// so the capacity shrank and a long stream reallocated again and again.
func TestReaderReusesItsBuffer(t *testing.T) {
	cp := page(t, 37)
	src := bytes.Repeat([]byte{0xC1}, 4096*200) // 200 chunks of input
	buf := make([]byte, 64)
	allocs := testing.AllocsPerRun(3, func() {
		r := ebcdic.NewReader(cp, bytes.NewReader(src))
		total := 0
		for {
			n, err := r.Read(buf)
			total += n
			if err != nil {
				break
			}
		}
		if total != len(src) {
			t.Fatalf("read %d bytes, want %d", total, len(src))
		}
	})
	if allocs > 10 { // the reader, bytes.Reader and the two buffers; not one per chunk
		t.Errorf("%v allocations for a 200-chunk stream", allocs)
	}
}
