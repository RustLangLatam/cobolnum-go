package record_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/RustLangLatam/cobolnum-go/copybook"
	"github.com/RustLangLatam/cobolnum-go/record"
)

const benchCpy = `
01 CUST.
   05 ID      PIC 9(9).
   05 NAME    PIC X(20).
   05 BAL     PIC S9(9)V99 COMP-3.
   05 LIMIT   PIC S9(7)V99.
   05 CNT     PIC S9(4) COMP.
   05 STATUS  PIC X.
   05 FILLER  PIC X(10).
`

func benchSchema(b *testing.B) (*record.Schema, []byte) {
	b.Helper()
	l, err := copybook.ParseString(benchCpy, copybook.Options{Format: copybook.Free})
	if err != nil {
		b.Fatal(err)
	}
	s, err := record.NewSchema(l.Roots[0], record.GnuCOBOL())
	if err != nil {
		b.Fatal(err)
	}
	r, _ := s.New(nil)
	for ref, v := range map[string]string{"ID": "123456789", "NAME": "ACME CORP", "BAL": "-1234.56", "LIMIT": "5000.00", "CNT": "42", "STATUS": "A"} {
		f, _ := r.Field(ref)
		if err := f.SetString(v); err != nil {
			b.Fatal(err)
		}
	}
	return s, r.Bytes()
}

// BenchmarkDecode1MFixed reads one million fixed records through
// FixedReader, wraps each and decodes three fields.
func BenchmarkDecode1MFixed(b *testing.B) {
	s, one := benchSchema(b)
	const n = 1_000_000
	file := bytes.Repeat(one, n)
	id, _ := s.Resolve("ID")
	bal, _ := s.Resolve("BAL")
	name, _ := s.Resolve("NAME")
	b.SetBytes(int64(len(file)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rd := record.NewFixedReader(bytes.NewReader(file), s.Size())
		count := 0
		for {
			raw, err := rd.Next()
			if err == io.EOF {
				break
			}
			rec, err := s.Wrap(raw)
			if err != nil {
				b.Fatal(err)
			}
			for _, rf := range []record.Ref{id, bal} {
				f, _ := rec.Get(rf)
				if _, err := f.Dec(); err != nil {
					b.Fatal(err)
				}
			}
			f, _ := rec.Get(name)
			if _, err := f.Text(); err != nil {
				b.Fatal(err)
			}
			count++
		}
		if count != n {
			b.Fatalf("%d records", count)
		}
	}
}

// BenchmarkDecodeRecord is the cost of one record of the benchmark above.
func BenchmarkDecodeRecord(b *testing.B) {
	s, one := benchSchema(b)
	id, _ := s.Resolve("ID")
	bal, _ := s.Resolve("BAL")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		rec, _ := s.Wrap(one)
		f, _ := rec.Get(id)
		f.Dec()
		f, _ = rec.Get(bal)
		f.Dec()
	}
}

func BenchmarkTreeAndValidate(b *testing.B) {
	s, one := benchSchema(b)
	rec, _ := s.Wrap(one)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := rec.Tree(); err != nil {
			b.Fatal(err)
		}
		if bad, _ := rec.Validate(); len(bad) != 0 {
			b.Fatal(bad)
		}
	}
}
