# Test data of package copybook

## carddemo/

Parse-only corpus of public copybooks. Every file is copied unchanged.

- Project: AWS CardDemo, `aws-samples/aws-mainframe-modernization-carddemo`
- Source: https://github.com/aws-samples/aws-mainframe-modernization-carddemo
- Directory: `app/cpy`
- Commit: `59cc6c2fd7ebd7ef7925cad552a01a4b8b6e4d5e`
- Raw URL of a file: `https://raw.githubusercontent.com/aws-samples/aws-mainframe-modernization-carddemo/59cc6c2fd7ebd7ef7925cad552a01a4b8b6e4d5e/app/cpy/<name>`
- Licence: Apache License 2.0 (the repository licence, and the notice at the top of the files)

The 30 files are all of `app/cpy` at that commit. Three of them,
`CSSETATY.cpy`, `CSSTRPFY.cpy` and `CSUTLDPY.cpy`, are PROCEDURE DIVISION text
and are kept to test that a copybook with statements is refused with a line and
a column. The others are data descriptions. Where a file states its record
length in a comment (`RECLN`), `corpus_test.go` checks that the computed size
equals it. `CVEXPORT.cpy` has five record layouts over one area with
REDEFINES, and `COADM02Y.cpy` and `COMEN02Y.cpy` redefine an area with a larger
table, which IBM compilers accept and GnuCOBOL refuses (ADR-025).

## Not included

IBM's CICS GenApp (`cicsdev/cics-genapp`) is under the Eclipse Public
License 2.0, a copyleft licence, so none of it is copied here. The record
package has its own copybooks under `record/testdata`, written for this
module.
