---
id: ADR-026
title: Record stream formats
date: 2026-11-22
status: accepted
relates-to:
  - record/stream.go
---

# ADR-026: Record stream formats

## Context

Files that hold COBOL records have several framings. The module reads and
writes the ones that need no operating-system call and no external format
library.

## Decision

1. **RECFM F and FB.** A run of records of one length, with no framing. A short
   final record is an error wrapping `io.ErrUnexpectedEOF`; `PadLast` accepts it.
2. **IBM i flat files** have no RDW or BDW, so they are the same bytes as F.
   When the record has OCCURS DEPENDING ON, `SchemaReader` frames each record from
   the counts inside it: it reads the first count's bytes, works out the length,
   then reads the rest.
3. **RECFM V and VB.** The block descriptor word (BDW) and the record descriptor
   word (RDW) are 4 bytes: a big-endian 16-bit length that includes the 4 bytes,
   then 2 reserved bytes (Documented: Programming Guide SC27-8714-03, "Layout of
   format-V records", page 171). The reader requires the reserved bytes to be
   zero, which refuses spanned records (Chosen). The length is 15 bits: a set
   top bit marks an extended or spanned block, which is not supported. The
   writer therefore refuses a `BlockSize` above 32767 (`MaxBlockSize`) and the
   reader refuses a block with the top bit set, so the two agree. Extended BDW
   is not implemented (Chosen). `Blocked: false` reads and writes
   RDW records only, which is how a transfer that keeps the RDW delivers V
   files (Chosen). `RecordsPerBlock: 1` writes V as the Programming Guide lays it
   out, a BDW and an RDW before every record.
4. **LINE SEQUENTIAL.** Lines end with LF or CR LF. The reader pads a short line
   with spaces and cuts a long one to `Size`, as a read into a fixed record area
   does; the writer trims trailing spaces and refuses a record that holds a line
   feed. Both are checked against a file written by GnuCOBOL 3.1.2 (Verified).
   A line longer than `MaxLine` (1 MiB by default) is an error, so a file with no
   line feed cannot use unbounded memory.
5. Readers reuse the slice they return, so a record is valid until the next call.
   After an error other than `io.EOF` a reader is unusable. A fixed reader with an
   impossible record length returns an error from `Next` instead of allocating.

## Not covered

Spanned records (VS, VBS), undefined format, and extended BDW. GnuCOBOL writes no
RDW or BDW, so V and VB are tested against the layout of the manual and against
the round trip, not against a compiler.
