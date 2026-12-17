package trace_test

import (
	"testing"

	"github.com/AliMoharramy/Axiom/internal/trace"
)

func TestMarshalPreservesFalseAndSelectedGuardFields(t *testing.T) {
	matchedFalse := false
	matchedTrue := true
	result := trace.Result{
		SpecVersion: "0.1",
		Decision:    "withdrawal",
		Outcome:     trace.Deny,
		Reason:      "identity failed",
		Trace: []trace.Event{
			{Rule: 1, Matched: &matchedFalse},
			{Rule: 2, Matched: &matchedTrue, Outcome: trace.Deny, Reason: "identity failed"},
		},
	}
	got, err := trace.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"spec_version":"0.1","decision":"withdrawal","outcome":"deny","reason":"identity failed","trace":[{"rule":1,"matched":false},{"rule":2,"matched":true,"outcome":"deny","reason":"identity failed"}]}`
	if string(got) != want {
		t.Fatalf("Marshal() = %s, want %s", got, want)
	}
}

func TestMarshalFallbackOmitsMatchedAndKeepsOrderedIndex(t *testing.T) {
	result := trace.Result{
		SpecVersion: "0.1",
		Decision:    "d",
		Outcome:     trace.Allow,
		Reason:      "fallback",
		Trace:       []trace.Event{{Rule: 4, Outcome: trace.Allow, Reason: "fallback"}},
	}
	got, err := trace.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"spec_version":"0.1","decision":"d","outcome":"allow","reason":"fallback","trace":[{"rule":4,"outcome":"allow","reason":"fallback"}]}`
	if string(got) != want {
		t.Fatalf("Marshal() = %s, want %s", got, want)
	}
}
