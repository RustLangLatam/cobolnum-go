package record_test

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"strings"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/copybook"
	"github.com/RustLangLatam/cobolnum-go/record"
)

const customerCpy = `
01 CUSTOMER.
   05 CUST-ID    PIC 9(6).
   05 CUST-NAME  PIC X(10).
   05 BALANCE    PIC S9(7)V99 COMP-3.
   05 STATUS-CD  PIC X.
      88 ACTIVE  VALUE "A".
      88 CLOSED  VALUE "C" "X".
   05 PHONE-COUNT PIC 9.
   05 PHONE OCCURS 0 TO 3 TIMES DEPENDING ON PHONE-COUNT PIC X(8).
`

// ExampleNewVBReader reads a RECFM VB file, which has a block descriptor word
// and a record descriptor word in front of every record, and prints a field of
// each record. The records are variable because of OCCURS DEPENDING ON.
func ExampleNewVBReader() {
	l, _ := copybook.ParseString(customerCpy, copybook.Options{Format: copybook.Free})
	cfg, _ := record.IBM(37)
	schema, _ := record.NewSchema(l.Roots[0], cfg)

	// Build a file with this module's writer: two records in one block.
	var file bytes.Buffer
	w := record.NewVBWriter(&file, record.VBOptions{Blocked: true, BlockSize: 200})
	for _, c := range []struct {
		name   string
		phones []string
	}{{"ANNA", []string{"555-0100"}}, {"BOB", []string{"555-0101", "555-0102"}}} {
		rec, _ := schema.New(map[string]int{"PHONE-COUNT": len(c.phones)})
		f, _ := rec.Field("CUST-NAME")
		f.SetText(c.name)
		f, _ = rec.Field("BALANCE")
		f.SetString("1234.50")
		for i, p := range c.phones {
			f, _ = rec.Field(fmt.Sprintf("PHONE (%d)", i+1))
			f.SetText(p)
		}
		w.Write(rec.Bytes())
	}
	w.Close()
	fmt.Printf("%d bytes, block descriptor % x\n", file.Len(), file.Bytes()[:4])

	r := record.NewVBReader(&file, record.VBOptions{Blocked: true})
	for {
		raw, err := r.Next()
		if err == io.EOF {
			break
		}
		rec, err := schema.Wrap(raw)
		if err != nil {
			fmt.Println(err)
			return
		}
		name, _ := rec.Field("CUST-NAME")
		text, _ := name.Text()
		bal, _ := rec.Field("BALANCE")
		d, _ := bal.Dec()
		fmt.Printf("%d bytes  %s  %s\n", len(raw), text, d.Plain())
	}
	// Output:
	// 82 bytes, block descriptor 00 52 00 00
	// 31 bytes  ANNA        1234.50
	// 39 bytes  BOB         1234.50
}

func ExampleRecord_Field() {
	l, _ := copybook.ParseString(`
01 ORDER.
   05 LN OCCURS 3 TIMES.
      10 CODE   PIC X(2).
      10 AMOUNT PIC S9(3)V99.
`, copybook.Options{Format: copybook.Free})
	schema, _ := record.NewSchema(l.Roots[0], record.GnuCOBOL())
	rec, _ := schema.New(nil)

	f, _ := rec.Field("AMOUNT OF LN (2)")
	f.SetString("-12.5")
	fmt.Println(f.Path(), f.Offset(), string(f.Bytes()))
	d, _ := f.Dec()
	fmt.Println(d.Plain())

	_, err := rec.Field("AMOUNT OF LN (4)")
	fmt.Println(err)
	// Output:
	// ORDER.LN(2).AMOUNT 9 0125p
	// -12.50
	// record: bad reference: subscript 4 of LN is beyond its 3 occurrences
}

func ExampleRecord_Cond() {
	l, _ := copybook.ParseString(customerCpy, copybook.Options{Format: copybook.Free})
	schema, _ := record.NewSchema(l.Roots[0], record.GnuCOBOL())
	rec, _ := schema.New(nil)
	f, _ := rec.Field("STATUS-CD")
	f.SetText("X")
	active, _ := rec.Cond("ACTIVE")
	closed, _ := rec.Cond("CLOSED")
	fmt.Println(active, closed)
	// Output: false true
}

func ExampleRecord_Tree() {
	l, _ := copybook.ParseString(`
01 MSG.
   05 KIND  PIC X.
   05 BODY  PIC X(6).
   05 AS-NUMBERS REDEFINES BODY.
      10 LOW-PART  PIC 9(3).
      10 HIGH-PART PIC 9(3).
`, copybook.Options{Format: copybook.Free})
	schema, _ := record.NewSchema(l.Roots[0], record.GnuCOBOL())
	rec, _ := schema.Wrap([]byte("N001002"))

	show := func(views ...string) {
		tree, _ := rec.Tree(views...)
		var parts []string
		tree.Walk(func(n *record.Node) bool {
			if len(n.Children) == 0 {
				parts = append(parts, fmt.Sprintf("%s=%q", n.Name(), n.Text))
			}
			return true
		})
		fmt.Println(strings.Join(parts, " "))
	}
	show()             // the default view is the redefined item
	show("AS-NUMBERS") // an explicit choice
	// Output:
	// KIND="N" BODY="001002"
	// KIND="N" LOW-PART="001" HIGH-PART="002"
}

func ExampleRecord_Validate() {
	l, _ := copybook.ParseString("01 R.\n 05 QTY PIC S9(3) COMP-3.\n 05 PRICE PIC 9(3).\n", copybook.Options{Format: copybook.Free})
	schema, _ := record.NewSchema(l.Roots[0], record.GnuCOBOL())
	rec, _ := schema.Wrap([]byte{0x01, 0x2C, '1', 'X', '3'})
	bad, _ := rec.Validate()
	for _, b := range bad {
		fmt.Println(b.Path)
	}
	qty, _ := rec.Field("QTY")
	d, _ := qty.Dec() // the other fields still decode
	fmt.Println(d.Plain())
	// Output:
	// R.PRICE
	// 12
}

func ExampleField_Move() {
	l, _ := copybook.ParseString(`
01 R.
   05 AMT   PIC S9(5)V99.
   05 SHOWN PIC $$,$$9.99.
   05 CODE  PIC X(4).
`, copybook.Options{Format: copybook.Free})
	schema, _ := record.NewSchema(l.Roots[0], record.GnuCOBOL())
	rec, _ := schema.New(nil)
	amt, _ := rec.Field("AMT")
	amt.SetString("1234.567")
	shown, _ := rec.Field("SHOWN")
	shown.Move(amt)
	code, _ := rec.Field("CODE")
	code.Move(amt) // a decimal item cannot be moved to an alphanumeric one
	text, _ := shown.Text()
	fmt.Println(text)

	group, _ := rec.Field("R")
	other, _ := schema.New(nil)
	og, _ := other.Field("R")
	og.Move(group) // group MOVE: the bytes
	fmt.Println(bytes.Equal(other.Bytes(), rec.Bytes()))
	// Output:
	// $1,234.56
	// true
}

func ExampleRecord_Initialize() {
	l, _ := copybook.ParseString(`
01 R.
   05 N  PIC 9(3).
   05 X  PIC X(3).
   05 P  PIC S9(3) COMP-3.
`, copybook.Options{Format: copybook.Free})
	schema, _ := record.NewSchema(l.Roots[0], record.GnuCOBOL())
	rec, _ := schema.Wrap(bytes.Repeat([]byte("z"), 8))
	rec.Initialize("", record.InitOptions{})
	fmt.Printf("%q\n", rec.Bytes())
	rec.Initialize("", record.InitOptions{Replacing: map[copybook.Kind]record.Value{
		copybook.Numeric:      record.NumberValue(cobolnum.MustNum("7")),
		copybook.Alphanumeric: record.TextValue("ab"),
	}})
	fmt.Printf("%q\n", rec.Bytes())
	// Output:
	// "000   \x00\f"
	// "007ab \x00|"
}

func ExampleNewLineReader() {
	l, _ := copybook.ParseString("01 R.\n 05 ID PIC 9(3).\n 05 NAME PIC X(6).\n", copybook.Options{Format: copybook.Free})
	schema, _ := record.NewSchema(l.Roots[0], record.GnuCOBOL())
	// Short lines are padded with spaces, as a LINE SEQUENTIAL read does.
	r := record.NewLineReader(bytes.NewReader([]byte("001ANNA\n002BOB\n")), record.LineOptions{Size: schema.Size()})
	for {
		raw, err := r.Next()
		if err != nil {
			break
		}
		rec, _ := schema.Wrap(raw)
		f, _ := rec.Field("NAME")
		t, _ := f.Text()
		fmt.Printf("%q\n", t)
	}
	// Output:
	// "ANNA  "
	// "BOB   "
}

func ExampleNewSchemaReader() {
	// A file with no length fields: the counts inside each record frame it.
	l, _ := copybook.ParseString("01 R.\n 05 N PIC 9.\n 05 T OCCURS 1 TO 3 DEPENDING ON N PIC XX.\n", copybook.Options{Format: copybook.Free})
	schema, _ := record.NewSchema(l.Roots[0], record.GnuCOBOL())
	r := record.NewSchemaReader(bytes.NewReader([]byte("1aa"+"3aabbcc"+"2xxyy")), schema)
	for {
		raw, err := r.Next()
		if err != nil {
			break
		}
		fmt.Println(hex.EncodeToString(raw)[:2], len(raw))
	}
	// Output:
	// 31 3
	// 33 7
	// 32 5
}
