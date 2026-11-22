# Spec: package copybook

The words MUST and SHOULD are used as in RFC 2119.

## Requirement: source formats

`Parse` MUST read fixed format (columns 7 and 8 to 72, comment indicators `*`,
`/` and `D`, continuation `-` of words and literals, text after column 72
ignored) and free format (`*>` comments, `*` in column 1). `>>SOURCE FORMAT` MUST
switch the format.

#### Scenario: continued literal

- A literal left open at column 72 and continued after a `-` in column 7 is one
  literal that keeps the blanks up to column 72.

## Requirement: structure

`Parse` MUST accept levels 01 to 49, 66 with THRU, 77 and 88 with VALUE lists and
THRU ranges, FILLER and unnamed items, REDEFINES, OCCURS (fixed and TO ...
DEPENDING ON), INDEXED BY and ASCENDING and DESCENDING KEY. A group USAGE, SIGN
and (under IBM) SYNC MUST be inherited by the items below it, and a conflicting
USAGE MUST be an error.

#### Scenario: inheritance

- `01 R USAGE COMP-3. 05 A PIC 9(5).` gives A the usage COMP-3 and 3 bytes.
- `01 R USAGE COMP-3. 05 A PIC X.` is an error.

## Requirement: offsets and sizes

Every item MUST have `Offset`, `Size` and `Total` at the maximum length of every
variable table. A REDEFINES item MUST start at the offset of the redefined item.
A synchronized item MUST be aligned by the rule of the dialect, with the slack
bytes in `Slack`.

#### Scenario: IBM SYNC example

- The table of the Language Reference example (`COMP-PAY`, `COMP-HOURS`) has 2
  slack bytes before `COMP-PAY` and a 16-byte occurrence.

## Requirement: actual length

`ActualOffset`, `ActualSize` and `RecordSize` MUST give positions and lengths for
a set of counts. An item after a variable table MUST slide back by the unused
occurrences. A count outside its bounds MUST return an error wrapping `ErrCount`.

#### Scenario: slide

- `05 N PIC 9(2). 05 T OCCURS 1 TO 5 DEPENDING ON N PIC X(3). 05 A PIC X(2).`
  with N = 2 puts A at offset 8 and the record at 10 bytes.

## Requirement: names

`Lookup` MUST resolve a reference with qualifiers from the inside out, with the
qualifiers not necessarily adjacent, case-insensitively, and MUST return
`ErrAmbiguous` or `ErrNotFound` otherwise.

## Requirement: COPY REPLACING

`ApplyReplacing` MUST work on text-words, try the pairs in declared order at each
position, make one pass, treat parentheses and colons as separators, and be
deterministic. `LEADING` and `TRAILING` MUST be accepted as an extension on single
words.

#### Scenario: single pass

- Pairs `A BY B` and `B BY C` on the text `A B` give `B C`.

#### Scenario: word boundaries

- `==ID== BY ==QQ==` changes `ID` and does not change `ID-X` or `MYID`.
- `==:N:== BY ==5==` changes `PIC X(:N:)` into `PIC X(5)`.

## Requirement: records are not tables

`OCCURS` MUST be refused on level 01 and 77.

## Requirement: memory

A source MUST NOT make `Parse` or `ApplyReplacing` allocate more than a few
hundred megabytes: tokens are limited to `MaxTokens`.

## Requirement: errors and limits

Every error MUST be an `*Error` with a line and a column. No input MAY make
`Parse`, `ApplyReplacing` or `ParseReplacing` panic. The limits `MaxSource`,
`MaxTokenLen`, `MaxTokens`, `MaxItems`, `MaxDepth`, `MaxOccurs`, `MaxOccursProduct`,
`MaxRecordSize`, `MaxValues` and `MaxReplacements` MUST be enforced.

#### Scenario: hostile input

- `FuzzParse` and `FuzzReplacing` run without a failure, and a layout that
  `Parse` accepts has every item inside its record.
