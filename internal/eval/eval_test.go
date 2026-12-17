package eval_test

import (
	"errors"
	"testing"

	"github.com/AliMoharramy/Axiom/internal/checker"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/eval"
	"github.com/AliMoharramy/Axiom/internal/host"
	"github.com/AliMoharramy/Axiom/internal/parser"
	"github.com/AliMoharramy/Axiom/internal/source"
	"github.com/AliMoharramy/Axiom/internal/trace"
)

func compile(t *testing.T, text string) *checker.CheckedProgram {
	t.Helper()
	program, err := parser.Parse(source.New("eval.ax", text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	checked, err := checker.Check(program)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	return checked
}

func run(t *testing.T, text, decision, input string) (*trace.Result, error) {
	t.Helper()
	checked := compile(t, text)
	values, err := host.Decode(checked, decision, []byte(input))
	if err != nil {
		return nil, err
	}
	return eval.Evaluate(checked, decision, values)
}

func requireCode(t *testing.T, err error, code string) {
	t.Helper()
	var got *diagnostic.Diagnostic
	if !errors.As(err, &got) || got.Code != code {
		t.Fatalf("diagnostic = %v, want %s", err, code)
	}
}

func TestEvaluateFallbackAndOrderedFirstMatch(t *testing.T) {
	text := `decision d(x: Int) {
	when x > 0 { allow because "positive"; }
	when x == 0 { review because "zero"; }
	otherwise { deny because "negative"; }
}`
	result, err := run(t, text, "d", `{"x":0}`)
	if err != nil {
		t.Fatal(err)
	}
	if result.Outcome != trace.Review || result.Reason != "zero" || len(result.Trace) != 2 {
		t.Fatalf("result = %+v", result)
	}
	if result.Trace[0].Matched == nil || *result.Trace[0].Matched || result.Trace[1].Matched == nil || !*result.Trace[1].Matched {
		t.Fatalf("trace matched values = %+v", result.Trace)
	}

	result, err = run(t, text, "d", `{"x":-1}`)
	if err != nil {
		t.Fatal(err)
	}
	if result.Outcome != trace.Deny || len(result.Trace) != 3 || result.Trace[2].Matched != nil {
		t.Fatalf("fallback result = %+v", result)
	}
}

func TestEvaluateShortCircuitsAndPreservesCallOrder(t *testing.T) {
	text := `fn skipped() -> Bool { return false && (1 / 0 == 0); }
fn alsoSkipped() -> Bool { return true || (1 / 0 == 0); }
decision d() {
	when skipped() == false && alsoSkipped() { allow because "short-circuited"; }
	otherwise { deny because "unexpected"; }
}`
	result, err := run(t, text, "d", `{}`)
	if err != nil {
		t.Fatalf("short-circuited expression failed: %v", err)
	}
	if result.Outcome != trace.Allow || result.Reason != "short-circuited" {
		t.Fatalf("result = %+v", result)
	}
}

func TestEvaluationFailureReturnsNoResult(t *testing.T) {
	text := `decision d() {
	when 1 / 0 == 0 { allow because "must not return"; }
	otherwise { deny because "fallback"; }
}`
	result, err := run(t, text, "d", `{}`)
	if result != nil {
		t.Fatalf("evaluation error returned result %+v", result)
	}
	requireCode(t, err, diagnostic.ArithmeticError)
}

func TestFirstTrueGuardStopsBeforeLaterRules(t *testing.T) {
	text := `decision d() {
when true { allow because "first"; }
when 1 / 0 == 0 { deny because "must not run"; }
otherwise { review because "must not run"; }
}`
	result, err := run(t, text, "d", `{}`)
	if err != nil {
		t.Fatal(err)
	}
	if result.Outcome != trace.Allow || result.Reason != "first" || len(result.Trace) != 1 {
		t.Fatalf("later rule was evaluated: %+v", result)
	}
}

func TestEvaluateRejectsNilAndZeroCheckedPrograms(t *testing.T) {
	var zero checker.CheckedProgram
	for _, program := range []*checker.CheckedProgram{nil, &zero} {
		result, err := eval.Evaluate(program, "d", nil)
		if result != nil {
			t.Fatalf("invalid checked program returned result %+v", result)
		}
		requireCode(t, err, diagnostic.RuntimeInvariantError)
	}
}
