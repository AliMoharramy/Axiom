package source

import "testing"

func TestPositionAndSpanUseByteColumns(t *testing.T) {
	file := New("sample.ax", "é\nx")
	tests := []struct {
		offset int
		line   int
		column int
	}{
		{offset: 0, line: 1, column: 1},
		{offset: 2, line: 1, column: 3},
		{offset: 3, line: 2, column: 1},
		{offset: 4, line: 2, column: 2},
	}
	for _, test := range tests {
		got := file.Position(test.offset)
		if got.Line != test.line || got.Column != test.column || got.Offset != test.offset {
			t.Errorf("Position(%d) = %+v, want line %d column %d", test.offset, got, test.line, test.column)
		}
	}
	got := file.Span(3, 4)
	if got != (Span{Start: 3, End: 4, Line: 2, Column: 1}) {
		t.Fatalf("Span(3, 4) = %+v", got)
	}
}

func TestPositionClampsOffsets(t *testing.T) {
	file := New("sample.ax", "a")
	if got := file.Position(-1); got != (Position{Offset: 0, Line: 1, Column: 1}) {
		t.Fatalf("Position(-1) = %+v", got)
	}
	if got := file.Position(9); got != (Position{Offset: 1, Line: 1, Column: 2}) {
		t.Fatalf("Position(9) = %+v", got)
	}
}
