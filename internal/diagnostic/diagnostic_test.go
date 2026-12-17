package diagnostic

import (
	"encoding/json"
	"testing"

	"github.com/AliMoharramy/Axiom/internal/source"
)

func TestDiagnosticJSONHasStableShape(t *testing.T) {
	span := source.Span{Start: 2, End: 3, Line: 1, Column: 3}
	encoded, err := json.Marshal(At(SyntaxError, "unexpected token", span))
	if err != nil {
		t.Fatal(err)
	}
	want := "{\"code\":\"AX201\",\"message\":\"unexpected token\",\"span\":{\"start\":2,\"end\":3,\"line\":1,\"column\":3}}"
	if string(encoded) != want {
		t.Fatalf("diagnostic JSON = %s, want %s", encoded, want)
	}
}
