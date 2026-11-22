# Getting Started

```sh
go get github.com/RustLangLatam/cobolnum-go
```

The module needs Go 1.17 or later and no cgo.

## One statement, step by step

```cobol
01 PRICE  PIC S9(4)V999 VALUE 19.995.
01 QTY    PIC 9(5)      VALUE 3.
01 TOTAL  PIC S9(7)V99.
...
COMPUTE TOTAL ROUNDED = PRICE * QTY
    ON SIZE ERROR PERFORM REPORT-OVERFLOW
END-COMPUTE
```

```go
price, _, _ := cobolnum.Pic{Digits: 7, Scale: 3, Signed: true}.ParseDec("19.995", cobolnum.Truncation)
qty, _, _ := cobolnum.Pic{Digits: 5}.ParseDec("3", cobolnum.Truncation)
total := cobolnum.Pic{Digits: 9, Scale: 2, Signed: true}.Zero()

ctx := cobolnum.GnuExtend
result := ctx.Mul(price.Num(), qty.Num())

total, sizeErr := total.Set(result, cobolnum.Rounded, true) // true: ON SIZE ERROR is present
if sizeErr {
	reportOverflow() // total kept its old value
}
fmt.Println(total.Plain()) // 59.99
```

1. Describe each item with a `Pic`. `Digits` counts every digit, `Scale` the
   implied decimals after `V`.
2. Read values with `ParseDec`, or decode them with `UnpackPacked` or
   `UnpackZonedAs`.
3. Evaluate the expression with one `Ctx`. Pass the values through
   `Dec.Num()`.
4. Store with `Dec.Set`. Its third argument says whether the statement has
   ON SIZE ERROR. The returned bool is the size-error condition.

## The same statement under IBM rules

An IBM-family context needs the statement's dmax: the largest number of
decimal places among the receivers and the operands that are not divisors.

```go
dmax := cobolnum.Dmax([]cobolnum.Pic{total.Pic()}, true, price.Num(), qty.Num())
ctx := cobolnum.IBMExtend.Stmt(dmax)
result := ctx.Mul(price.Num(), qty.Num())
```

The second argument of `Dmax` is `true` when the statement has ROUNDED. See
[IBM Enterprise COBOL](./dialects/ibm-enterprise.md) for why.

## Runnable examples

`example_test.go` holds runnable examples for each part of the API. They run
with the tests and appear in `go doc`:

```sh
go test -run Example -v .
go doc -all github.com/RustLangLatam/cobolnum-go
```
