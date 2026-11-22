package copybook

import "fmt"

// Limits. Every one is a hard stop that returns an *Error; none can be
// raised by the input. They bound memory and time for hostile text.
const (
	// MaxSource is the largest source accepted, in bytes.
	MaxSource = 8 << 20
	// MaxTokens is the largest number of tokens in one source or REPLACING
	// operation. It bounds memory: a token takes about 50 bytes, so a hostile
	// 8 MiB source of one-character words costs about 100 MB, not 1 GB.
	MaxTokens = 1 << 20
	// MaxTokenLen is the longest token (a word or a literal), in bytes.
	MaxTokenLen = 4096
	// MaxItems is the largest number of entries (data items, 66 and 88
	// entries together) in one copybook.
	MaxItems = 50000
	// MaxDepth is the deepest group nesting. Level numbers stop at 49, so
	// this is only reached by a hostile copybook.
	MaxDepth = 49
	// MaxOccurs is the largest OCCURS count of one entry.
	MaxOccurs = 1 << 20
	// MaxOccursProduct is the largest product of the maximum counts of an
	// entry and all the tables that contain it.
	MaxOccursProduct = 1 << 20
	// MaxRecordSize is the largest size, in bytes, of a record at its maximum
	// length.
	MaxRecordSize = 16 << 20
	// MaxValues is the largest number of values or ranges in one VALUE
	// clause.
	MaxValues = 4096
	// MaxReplacements is the largest number of pairs ApplyReplacing takes.
	MaxReplacements = 1024
)

// Error is a syntax or layout error with its position. Line and Col are
// 1-based and refer to the source text given to Parse (or to ApplyReplacing);
// Col counts bytes. A zero Line means the position is unknown.
type Error struct {
	Line, Col int
	Msg       string
}

func (e *Error) Error() string {
	if e.Line == 0 {
		return "copybook: " + e.Msg
	}
	return fmt.Sprintf("copybook: line %d, column %d: %s", e.Line, e.Col, e.Msg)
}

func errAt(line, col int, format string, args ...interface{}) *Error {
	return &Error{Line: line, Col: col, Msg: fmt.Sprintf(format, args...)}
}
