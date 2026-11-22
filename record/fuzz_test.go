//go:build go1.18

package record_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/RustLangLatam/cobolnum-go/copybook"
	"github.com/RustLangLatam/cobolnum-go/record"
)

func fuzzSchemas(f *testing.F) []*record.Schema {
	files, _ := filepath.Glob("testdata/*.cpy")
	var out []*record.Schema
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			f.Fatal(err)
		}
		l, err := copybook.Parse(src, copybook.Options{Dialect: copybook.GnuCOBOL})
		if err != nil {
			f.Fatal(err)
		}
		for _, cfg := range []record.Config{record.GnuCOBOL(), {EBCDIC: true, Float: record.FloatHFP}} {
			s, err := record.NewSchema(l.Roots[0], cfg)
			if err != nil {
				f.Fatal(err)
			}
			out = append(out, s)
		}
	}
	return out
}

// FuzzRecord: any bytes, wrapped by any schema, never panic. A record that
// wraps decodes to a tree whose bytes are the input, validates without
// failing, and every field can be read.
func FuzzRecord(f *testing.F) {
	schemas := fuzzSchemas(f)
	for _, r := range loadGolden(f) {
		b := mustHex(f, r.Hex)
		f.Add(b, uint8(0))
		f.Add(b, uint8(5))
	}
	f.Fuzz(func(t *testing.T, data []byte, which uint8) {
		s := schemas[int(which)%len(schemas)]
		// a fixed record takes exactly its size: pad or cut
		if !s.Variable() {
			buf := make([]byte, s.Size())
			copy(buf, data)
			data = buf
		}
		rec, err := s.Wrap(append([]byte(nil), data...))
		if err != nil {
			return
		}
		tree, err := rec.Tree()
		if err != nil {
			t.Fatalf("tree: %v", err)
		}
		if !bytes.Equal(tree.Bytes(), data) {
			t.Fatal("tree changed the bytes")
		}
		if _, err := rec.Validate(); err != nil {
			t.Fatalf("validate: %v", err)
		}
		tree.Walk(func(n *record.Node) bool {
			n.Field.Class()
			n.Field.Text()
			n.Field.Num()
			return true
		})
		if _, err := tree.Canonical(); err != nil {
			t.Fatalf("canonical: %v", err)
		}
		c := rec.Clone()
		if err := c.Initialize("", record.InitOptions{}); err != nil {
			t.Fatalf("initialize: %v", err)
		}
		if len(c.Bytes()) != len(data) {
			t.Fatal("initialize changed the length")
		}
		if _, err := s.Wrap(c.Bytes()); err != nil {
			t.Fatalf("an initialised record must wrap: %v", err)
		}
	})
}

// FuzzStreams: the readers never panic and never return more than the input
// holds; what VBWriter writes, VBReader reads back.
func FuzzStreams(f *testing.F) {
	f.Add([]byte("\x00\x06\x00\x00ab\x00\x04\x00\x00"), uint8(0), []byte("rec"))
	f.Add([]byte("a\r\nb\nc"), uint8(2), []byte("x"))
	f.Fuzz(func(t *testing.T, data []byte, mode uint8, rec []byte) {
		var rd record.Reader
		switch mode % 5 {
		case 0:
			rd = record.NewVBReader(bytes.NewReader(data), record.VBOptions{})
		case 1:
			rd = record.NewVBReader(bytes.NewReader(data), record.VBOptions{Blocked: true})
		case 2:
			rd = record.NewLineReader(bytes.NewReader(data), record.LineOptions{MaxLine: 64, Size: int(mode % 7)})
		case 3:
			rd = record.NewFixedReader(bytes.NewReader(data), 1+int(mode%9))
		default:
			s, _ := record.NewSchema(mustSchemaRoot(t), record.GnuCOBOL())
			rd = record.NewSchemaReader(bytes.NewReader(data), s)
		}
		total := 0
		for i := 0; i <= len(data)+1; i++ {
			b, err := rd.Next()
			if err != nil {
				break
			}
			total += len(b)
		}
		if mode%5 < 2 && total > len(data) {
			t.Fatalf("read %d bytes from %d", total, len(data))
		}
		for _, blocked := range []bool{false, true} {
			var out bytes.Buffer
			w := record.NewVBWriter(&out, record.VBOptions{Blocked: blocked, BlockSize: 64})
			if err := w.Write(rec); err != nil {
				continue
			}
			w.Close()
			r := record.NewVBReader(&out, record.VBOptions{Blocked: blocked})
			got, err := r.Next()
			if err != nil || !bytes.Equal(got, rec) {
				t.Fatalf("round trip blocked=%v: %q %v", blocked, got, err)
			}
			if _, err := r.Next(); err != io.EOF {
				t.Fatalf("after the record: %v", err)
			}
		}
	})
}

func mustSchemaRoot(t *testing.T) *copybook.Item {
	l, err := copybook.ParseString("01 R.\n 05 N PIC 9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC X.\n 05 Z PIC X.\n", copybook.Options{Format: copybook.Free})
	if err != nil {
		t.Fatal(err)
	}
	return l.Roots[0]
}
