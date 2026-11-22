package copybook_test

import (
	"fmt"

	"github.com/RustLangLatam/cobolnum-go/copybook"
)

func ExampleParseString() {
	l, err := copybook.ParseString(`
       01 ORDER.
          05 ID        PIC 9(6).
          05 NAME      PIC X(20).
          05 TOTAL     PIC S9(7)V99 COMP-3.
          05 NOTE      PIC X(30).
`, copybook.Options{Format: copybook.Free})
	if err != nil {
		fmt.Println(err)
		return
	}
	l.Roots[0].Walk(func(it *copybook.Item) bool {
		fmt.Printf("%-12s offset %2d size %2d\n", it.Path(), it.Offset, it.Size)
		return true
	})
	// Output:
	// ORDER        offset  0 size 61
	// ORDER.ID     offset  0 size  6
	// ORDER.NAME   offset  6 size 20
	// ORDER.TOTAL  offset 26 size  5
	// ORDER.NOTE   offset 31 size 30
}

func ExampleItem_Lookup() {
	l, _ := copybook.ParseString(`
01 ORDER.
   05 ITEM-COUNT PIC 99.
   05 LINE-ITEM OCCURS 1 TO 5 TIMES DEPENDING ON ITEM-COUNT.
      10 SKU PIC X(8).
      10 QTY PIC S9(5) COMP-3.
`, copybook.Options{Format: copybook.Free})
	order := l.Roots[0]
	qty, _ := order.Lookup("QTY", "LINE-ITEM")
	fmt.Println(qty.Path(), qty.Offset, qty.Size, qty.Usage)
	fmt.Println("record:", order.MinSize, "to", order.Size, "bytes")

	// Where the third item of a table with 2 occurrences would be: the
	// counts decide where the items that follow a table are.
	counts := func(*copybook.Item) (int, error) { return 2, nil }
	n, _ := order.RecordSize(counts)
	fmt.Println("with 2 items:", n)
	// Output:
	// ORDER.LINE-ITEM.QTY 10 3 COMP-3
	// record: 13 to 57 bytes
	// with 2 items: 24
}

func ExampleApplyReplacing() {
	library := `       01 :TAG:-REC.
          05 :TAG:-ID  PIC 9(:N:).
`
	pairs, _ := copybook.ParseReplacing("LEADING ==:TAG:== BY ==ORD== ==:N:== BY ==6==")
	text, _ := copybook.ApplyReplacing([]byte(library), copybook.Fixed, pairs)
	fmt.Print(text)
	l, _ := copybook.ParseString(text, copybook.Options{Format: copybook.Free})
	fmt.Println(l.Roots[0].Name, l.Roots[0].Size)
	// Output:
	// 01 ORD-REC.
	// 05 ORD-ID PIC 9(6).
	// ORD-REC 6
}

func ExampleError() {
	_, err := copybook.ParseString("01 R.\n   05 A PIC X(3)\n   05 B PIC 9.\n", copybook.Options{Format: copybook.Free})
	fmt.Println(err)
	// Output: copybook: line 3, column 4: unexpected "05" in a data description entry
}
