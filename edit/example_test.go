package edit_test

import (
	"errors"
	"fmt"

	cobolnum "github.com/RustLangLatam/cobolnum-go"
	"github.com/RustLangLatam/cobolnum-go/edit"
)

// MOVE of a signed amount to a numeric-edited item: zero suppression, a
// comma, a decimal point and a trailing CR.
func Example() {
	pic, _ := edit.Parse("ZZ,ZZ9.99CR", edit.Options{})
	for _, v := range []string{"1234.5", "-42", "0"} {
		s, _ := pic.MoveNum(cobolnum.MustNum(v))
		fmt.Printf("[%s]\n", s)
	}
	// Output:
	// [ 1,234.50  ]
	// [    42.00CR]
	// [     0.00  ]
}

// A floating currency symbol stands next to the first digit that shows.
func ExamplePicture_MoveNum_floating() {
	pic, _ := edit.Parse("$$$,$$9.99", edit.Options{})
	for _, v := range []string{"1234.5", "12.5", "0"} {
		s, _ := pic.MoveNum(cobolnum.MustNum(v))
		fmt.Printf("[%s]\n", s)
	}
	// Output:
	// [ $1,234.50]
	// [    $12.50]
	// [     $0.00]
}

// Check protection fills the suppressed positions with asterisks.
func ExamplePicture_MoveNum_checkProtection() {
	pic, _ := edit.Parse("***,**9.99", edit.Options{})
	s, _ := pic.MoveNum(cobolnum.MustNum("1234.5"))
	z, _ := pic.MoveNum(cobolnum.MustNum("0"))
	fmt.Printf("[%s]\n[%s]\n", s, z)
	// Output:
	// [**1,234.50]
	// [******0.00]
}

// A MOVE truncates: decimals that do not fit are cut, never rounded, and
// high-order digits that do not fit are dropped.
func ExamplePicture_MoveNum_truncation() {
	pic, _ := edit.Parse("99.9", edit.Options{})
	s, _ := pic.MoveNum(cobolnum.MustNum("1234.56"))
	fmt.Println(s)
	// Output: 34.5
}

// DECIMAL-POINT IS COMMA swaps the point and the grouping character, and
// CURRENCY SIGN changes the currency.
func ExampleOptions() {
	pic, _ := edit.Parse("$$$.$$9,99", edit.Options{DecimalPointIsComma: true})
	s, _ := pic.MoveNum(cobolnum.MustNum("12345.67"))
	fmt.Println(s)

	pic, _ = edit.Parse("###,##9.99", edit.Options{Currency: "#"})
	s, _ = pic.MoveNum(cobolnum.MustNum("12345.67"))
	fmt.Println(s)
	// Output:
	// $12.345,67
	// #12,345.67
}

// BLANK WHEN ZERO turns a zero into spaces.
func ExampleOptions_blankWhenZero() {
	pic, _ := edit.Parse("ZZ9.99", edit.Options{BlankWhenZero: true})
	s, _ := pic.MoveNum(cobolnum.MustNum("0"))
	fmt.Printf("[%s]\n", s)
	// Output: [      ]
}

// De-editing reads the value back; store it into the real receiver with
// Pic.Store, which truncates like a MOVE.
func ExamplePicture_Deedit() {
	pic, _ := edit.Parse("ZZ,ZZ9.99-", edit.Options{})
	d, _ := pic.Deedit(" 1,234.50-")
	fmt.Println(d.Plain())

	receiver := cobolnum.Pic{Digits: 5, Scale: 1, Signed: true}
	v, _ := receiver.Store(d.Num(), cobolnum.Truncation)
	fmt.Println(v.Plain())
	// Output:
	// -1234.50
	// -1234.5
}

// MOVE of a numeric item to an alphanumeric one sends the unsigned digits;
// JUSTIFIED RIGHT aligns them to the right.
func ExamplePicture_MoveDec() {
	qty, _, _ := cobolnum.Pic{Digits: 5, Signed: true}.ParseDec("-42", cobolnum.Truncation)
	left, _ := edit.Parse("X(8)", edit.Options{})
	right, _ := edit.Parse("X(8)", edit.Options{JustifiedRight: true})
	a, _ := left.MoveDec(qty)
	b, _ := right.MoveDec(qty)
	fmt.Printf("[%s]\n[%s]\n", a, b)
	// Output:
	// [00042   ]
	// [   00042]
}

// An alphanumeric receiver keeps the left end of a long value; JUSTIFIED
// RIGHT keeps the right end.
func ExamplePicture_MoveText() {
	left, _ := edit.Parse("X(5)", edit.Options{})
	right, _ := edit.Parse("X(5)", edit.Options{JustifiedRight: true})
	a, _ := left.MoveText("ABCDEFG")
	b, _ := right.MoveText("ABCDEFG")
	fmt.Println(a, b)

	date, _ := edit.Parse("XX/XX/XXXX", edit.Options{})
	d, _ := date.MoveText("31122026")
	fmt.Println(d)
	// Output:
	// ABCDE CDEFG
	// 31/12/2026
}

// An alphanumeric value moved to a numeric item is an unsigned integer: the
// receiver keeps the low-order digits.
func ExampleToNumeric() {
	d, _ := edit.ToNumeric("12345", cobolnum.Pic{Digits: 3})
	fmt.Println(d.Plain())

	_, err := edit.ToNumeric("-12", cobolnum.Pic{Digits: 3})
	fmt.Println(errors.Is(err, edit.ErrSource))
	// Output:
	// 345
	// true
}

// Parse tells the category of a picture and rejects an invalid one.
func ExampleParse() {
	for _, s := range []string{"S9(5)V99", "ZZ9.99", "X(10)", "XXBXX", "ZZ9.ZZ9"} {
		p, err := edit.Parse(s, edit.Options{})
		if err != nil {
			fmt.Printf("%-9s invalid\n", s)
			continue
		}
		fmt.Printf("%-9s %s, %d characters\n", s, p.Category(), p.Size())
	}
	// Output:
	// S9(5)V99  numeric, 7 characters
	// ZZ9.99    numeric-edited, 6 characters
	// X(10)     alphanumeric, 10 characters
	// XXBXX     alphanumeric-edited, 5 characters
	// ZZ9.ZZ9   invalid
}
