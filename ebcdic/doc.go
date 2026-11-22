// Package ebcdic converts between EBCDIC single-byte code pages and UTF-8, for
// COBOL PIC X (alphanumeric) data.
//
// A [CodePage] is looked up by CCSID with [Lookup]. The supported pages are
// 37, 273, 277, 278, 280, 284, 285, 297, 500, 871, 1047, the euro pages 1140
// to 1149, and CCSID 65535, which is an explicit pass-through (the IBM i "no
// conversion" job CCSID): bytes are neither decoded nor encoded.
//
// Every table page is a bijection of the 256 byte values onto 256 distinct
// code points, so decoding never fails and a decode followed by a strict
// encode returns the original bytes. Control bytes map to C0 and C1 control
// characters as the ICU tables define them. For example NEL (0x15) and LF
// (0x25) are U+0085 and U+000A in CCSID 37 and the other way round in CCSID
// 1047.
//
// Encoding a character the page does not hold is governed by the page's
// policy: the default substitutes the EBCDIC SUB byte 0x3F, [CodePage.Strict]
// returns an [UnmappableError], and [CodePage.Substitute] picks another byte.
// Invalid UTF-8 is handled the same way, one substitute per bad byte.
//
// The tables are generated from the ICU mapping files named by
// [SourceRevision]; see internal/gen. The package has no dependencies. Values
// are immutable and safe for concurrent use.
//
// The zoned-decimal codec in the parent package only handles the digit and
// sign bytes F0-F9, C0-C9 and D0-D9, which are the same in every page here, so
// it needs no code page.
package ebcdic

//go:generate sh -c "cd internal/gen && go run ."
