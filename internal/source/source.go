package source

import "sort"

const (
	MaxSourceBytes      = 65536
	MaxTokens           = 16384
	MaxNestingDepth     = 64
	MaxDeclarations     = 128
	MaxParameters       = 32
	MaxDecodedTextBytes = 4096
	MaxActiveCalls      = 32
	MaxEvaluationSteps  = 10000
)

// Position is a one-based line and byte column paired with a zero-based byte offset.
type Position struct {
	Offset int
	Line   int
	Column int
}

// Span is a half-open byte range and the one-based line and byte column at its start.
type Span struct {
	Start  int "json:\"start\""
	End    int "json:\"end\""
	Line   int "json:\"line\""
	Column int "json:\"column\""
}

// File stores immutable source text and line starts for byte-based location mapping.
type File struct {
	name       string
	text       string
	lineStarts []int
}

func New(name, text string) *File {
	lineStarts := []int{0}
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			lineStarts = append(lineStarts, i+1)
		}
	}
	return &File{name: name, text: text, lineStarts: lineStarts}
}

func (f *File) Name() string { return f.name }

func (f *File) Text() string { return f.text }

func (f *File) Len() int { return len(f.text) }

func (f *File) Position(offset int) Position {
	if offset < 0 {
		offset = 0
	}
	if offset > len(f.text) {
		offset = len(f.text)
	}
	lineIndex := sort.Search(len(f.lineStarts), func(i int) bool {
		return f.lineStarts[i] > offset
	}) - 1
	if lineIndex < 0 {
		lineIndex = 0
	}
	return Position{
		Offset: offset,
		Line:   lineIndex + 1,
		Column: offset - f.lineStarts[lineIndex] + 1,
	}
}

func (f *File) Span(start, end int) Span {
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}
	if end > len(f.text) {
		end = len(f.text)
	}
	position := f.Position(start)
	return Span{Start: start, End: end, Line: position.Line, Column: position.Column}
}
