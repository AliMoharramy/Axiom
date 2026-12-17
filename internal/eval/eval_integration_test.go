package eval_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/AliMoharramy/Axiom/internal/ast"
	"github.com/AliMoharramy/Axiom/internal/checker"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/eval"
	"github.com/AliMoharramy/Axiom/internal/host"
	"github.com/AliMoharramy/Axiom/internal/parser"
	"github.com/AliMoharramy/Axiom/internal/source"
	"github.com/AliMoharramy/Axiom/internal/trace"
	"github.com/AliMoharramy/Axiom/internal/value"
)

func TestWithdrawalConformanceD01ToD05(t *testing.T) {
	input, err := os.ReadFile("../../examples/withdrawal.ax")
	if err != nil {
		t.Fatal(err)
	}
	text := string(input)
	tests := []struct {
		name       string
		input      string
		outcome    trace.Outcome
		reason     string
		matched    []bool
		traceCount int
	}{
		{"D01 unknown identity", `{"amount":100,"identity":{"state":"unknown","reason":"missing"}}`, trace.Review, "Identity evidence missing", []bool{true}, 1},
		{"D02 known false identity", `{"amount":100,"identity":{"state":"known","value":false,"source":"demo-fixture","reference":"identity-001"}}`, trace.Deny, "Identity verification failed", []bool{false, true}, 2},
		{"D03 zero amount", `{"amount":0,"identity":{"state":"known","value":true,"source":"demo-fixture","reference":"identity-001"}}`, trace.Deny, "Invalid amount", []bool{false, false, true}, 3},
		{"D04 allow fallback", `{"amount":100,"identity":{"state":"known","value":true,"source":"demo-fixture","reference":"identity-001"}}`, trace.Allow, "Decision requirements satisfied", []bool{false, false, false}, 4},
		{"D05 unknown before negative amount", `{"amount":-1,"identity":{"state":"unknown","reason":"rejected"}}`, trace.Review, "Identity evidence missing", []bool{true}, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := run(t, text, "withdrawal", test.input)
			if err != nil {
				t.Fatal(err)
			}
			if result.Outcome != test.outcome || result.Reason != test.reason || len(result.Trace) != test.traceCount {
				t.Fatalf("result = %+v", result)
			}
			for index, expected := range test.matched {
				if result.Trace[index].Rule != index+1 || result.Trace[index].Matched == nil || *result.Trace[index].Matched != expected {
					t.Fatalf("trace event %d = %+v, want matched %t", index, result.Trace[index], expected)
				}
			}
			if test.traceCount == 4 && result.Trace[3].Matched != nil {
				t.Fatalf("fallback must omit matched: %+v", result.Trace[3])
			}
			selected := result.Trace[len(result.Trace)-1]
			if selected.Outcome != test.outcome || selected.Reason != test.reason {
				t.Fatalf("selected trace event = %+v", selected)
			}
			if test.name == "D04 allow fallback" {
				encoded, err := trace.Marshal(*result)
				if err != nil {
					t.Fatal(err)
				}
				want := `{"spec_version":"0.1","decision":"withdrawal","outcome":"allow","reason":"Decision requirements satisfied","trace":[{"rule":1,"matched":false},{"rule":2,"matched":false},{"rule":3,"matched":false},{"rule":4,"outcome":"allow","reason":"Decision requirements satisfied"}]}`
				if string(encoded) != want {
					t.Fatalf("withdrawal trace = %s, want %s", encoded, want)
				}
			}
		})
	}
}

func TestWithdrawalTraceIsDeterministicAndOmitsEvidenceMetadata(t *testing.T) {
	input, err := os.ReadFile("../../examples/withdrawal.ax")
	if err != nil {
		t.Fatal(err)
	}
	fixture := `{"amount":100,"identity":{"state":"known","value":true,"source":"private-source-should-not-leak","reference":"private-reference-should-not-leak"}}`
	first, err := run(t, string(input), "withdrawal", fixture)
	if err != nil {
		t.Fatal(err)
	}
	second, err := run(t, string(input), "withdrawal", fixture)
	if err != nil {
		t.Fatal(err)
	}
	firstJSON, err := trace.Marshal(*first)
	if err != nil {
		t.Fatal(err)
	}
	secondJSON, err := trace.Marshal(*second)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstJSON) != string(secondJSON) {
		t.Fatalf("same input produced different traces:\n%s\n%s", firstJSON, secondJSON)
	}
	for _, private := range []string{"private-source-should-not-leak", "private-reference-should-not-leak"} {
		if strings.Contains(string(firstJSON), private) {
			t.Fatalf("trace leaked evidence metadata %q: %s", private, firstJSON)
		}
	}
}

func TestCheckedProgramIsUnaffectedByCallerAndAccessorASTMutations(t *testing.T) {
	program, err := parser.Parse(source.New("mutation.ax", `decision d(x: Int) {
when x > 0 { allow because "positive"; }
otherwise { deny because "not positive"; }
}`))
	if err != nil {
		t.Fatal(err)
	}
	checked, err := checker.Check(program)
	if err != nil {
		t.Fatal(err)
	}
	callerDecision := program.Declarations[0].(*ast.DecisionDecl)
	callerDecision.Rules[0].Condition = &ast.LiteralExpr{Value: false, Kind: ast.BoolType}
	accessorCopy := checked.Program()
	accessorDecision := accessorCopy.Declarations[0].(*ast.DecisionDecl)
	accessorDecision.Fallback.Kind = ast.AllowOutcome
	accessorDecision.Rules[0].Condition = &ast.LiteralExpr{Value: false, Kind: ast.BoolType}

	values, err := host.Decode(checked, "d", []byte(`{"x":1}`))
	if err != nil {
		t.Fatal(err)
	}
	result, err := eval.Evaluate(checked, "d", values)
	if err != nil {
		t.Fatal(err)
	}
	if result.Outcome != trace.Allow || result.Reason != "positive" || len(result.Trace) != 1 || result.Trace[0].Matched == nil || !*result.Trace[0].Matched {
		t.Fatalf("mutated AST changed checked result: %+v", result)
	}
}

func TestCheckedIntegerArithmeticAndOverflowBoundaries(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		expected   string
	}{
		{"positive truncation", "7 / 3", "2"},
		{"negative truncation", "-7 / 3", "-2"},
		{"negative divisor", "7 / -3", "-2"},
		{"addition max boundary", "9223372036854775807 + 0", "9223372036854775807"},
		{"minimum literal construction", "(-9223372036854775807 - 1) + 0", "(-9223372036854775807 - 1)"},
		{"minimum multiplication by one", "(-9223372036854775807 - 1) * 1", "(-9223372036854775807 - 1)"},
		{"maximum multiplication by one", "9223372036854775807 * 1", "9223372036854775807"},
		{"ordinary multiplication", "6 * 7", "42"},
		{"ordinary subtraction", "5 - 8", "-3"},
		{"left-associated subtraction", "20 - 5 - 3", "12"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			text := `decision d() { when (` + test.expression + ") == " + test.expected + ` { allow because "ok"; } otherwise { deny because "wrong"; } }`
			result, err := run(t, text, "d", `{}`)
			if err != nil {
				t.Fatal(err)
			}
			if result.Outcome != trace.Allow {
				t.Fatalf("expression %q returned %+v", test.expression, result)
			}
		})
	}
	for _, expression := range []string{
		"9223372036854775807 + 1",
		"(-9223372036854775807 - 1) - 1",
		"3037000500 * 3037000500",
		"(-9223372036854775807 - 1) * -1",
		"-(-9223372036854775807 - 1)",
		"(-9223372036854775807 - 1) / -1",
		"1 / 0",
	} {
		t.Run("overflow "+expression, func(t *testing.T) {
			text := `decision d() { when ` + expression + ` == 0 { allow because "bad"; } otherwise { deny because "fallback"; } }`
			result, err := run(t, text, "d", `{}`)
			if result != nil {
				t.Fatalf("arithmetic failure returned result %+v", result)
			}
			requireCode(t, err, diagnostic.ArithmeticError)
		})
	}
}

func TestFunctionScopeUnitReturnPropagationAndGlobalCalls(t *testing.T) {
	text := `fn target() -> Int { return 11; }
fn unitValue() -> Unit { return; }
fn nested() -> Int {
 let n = 3;
 let u = unitValue();
 if true {
  let n = n + 4;
  if true { let n = n + 2; return n; } else { return 0; }
 } else { return n; }
}
fn shadowCall() -> Int { let target = 99; return target(); }
decision d() {
 when nested() == 9 && shadowCall() == 11 { allow because "scope and return"; }
 otherwise { deny because "incorrect scope"; }
}`
	result, err := run(t, text, "d", `{}`)
	if err != nil {
		t.Fatal(err)
	}
	if result.Outcome != trace.Allow {
		t.Fatalf("result = %+v", result)
	}
}

func TestEvidenceKnownFalseAndUnknownSurviveBindingsAndCalls(t *testing.T) {
	text := `fn pass(e: Evidence<Bool>) -> Evidence<Bool> { let saved = e; return saved; }
fn isKnownFalse(e: Evidence<Bool>) -> Bool {
 let copied = pass(e);
 if copied is unknown { return false; } else { return copied.value == false; }
}
decision d(e: Evidence<Bool>) {
 when isKnownFalse(e) { allow because "known false is preserved"; }
 otherwise { deny because "not known false"; }
}`
	knownFalse := `{"e":{"state":"known","value":false,"source":"fixture","reference":"ref-7"}}`
	result, err := run(t, text, "d", knownFalse)
	if err != nil || result == nil || result.Outcome != trace.Allow {
		t.Fatalf("Known false result = %+v, %v", result, err)
	}
	knownTrue := `{"e":{"state":"known","value":true,"source":"fixture","reference":"ref-8"}}`
	result, err = run(t, text, "d", knownTrue)
	if err != nil || result == nil || result.Outcome != trace.Deny {
		t.Fatalf("Known true result = %+v, %v", result, err)
	}
	unknown := `{"e":{"state":"unknown","reason":"missing"}}`
	result, err = run(t, text, "d", unknown)
	if err != nil || result == nil || result.Outcome != trace.Deny {
		t.Fatalf("Unknown result = %+v, %v", result, err)
	}
}

func TestEvaluateValidatesAllParametersBeforeRunningGuards(t *testing.T) {
	checked := compile(t, `decision d(x: Int, y: Bool) {
when 1 / 0 == 0 { allow because "should not run"; }
otherwise { deny because "fallback"; }
}`)
	result, err := eval.Evaluate(checked, "d", map[string]value.Value{"x": value.Int(1)})
	if result != nil {
		t.Fatalf("invalid host values returned result %+v", result)
	}
	requireCode(t, err, diagnostic.RuntimeInvariantError)
}

func TestFunctionArgumentsEvaluateLeftToRight(t *testing.T) {
	text := `fn accept(a: Int, b: Int) -> Int { return a; }
decision d() {
 when accept(1 / 0, 2 / 0) == 0 { allow because "bad"; }
 otherwise { deny because "fallback"; }
}`
	result, err := run(t, text, "d", `{}`)
	if result != nil {
		t.Fatalf("argument failure returned result %+v", result)
	}
	var got *diagnostic.Diagnostic
	if !errors.As(err, &got) || got.Code != diagnostic.ArithmeticError || got.Span == nil {
		t.Fatalf("diagnostic = %v", err)
	}
	if want := strings.Index(text, "1 / 0"); got.Span.Start != want {
		t.Fatalf("first evaluated error starts at %d, want left argument at %d", got.Span.Start, want)
	}
}

func TestEvaluateRejectsInvalidEvidenceReasonAndUnknownDecision(t *testing.T) {
	checked := compile(t, `decision d(e: Evidence<Bool>) {
when e is unknown { review because "unknown"; }
otherwise { allow because "known"; }
}`)
	invalid, err := value.UnknownEvidence(value.BoolKind, "not-a-contract-reason")
	if err != nil {
		t.Fatal(err)
	}
	result, err := eval.Evaluate(checked, "d", map[string]value.Value{"e": invalid})
	if result != nil {
		t.Fatalf("invalid evidence returned result %+v", result)
	}
	requireCode(t, err, diagnostic.RuntimeInvariantError)
	result, err = eval.Evaluate(checked, "missing", map[string]value.Value{"e": invalid})
	if result != nil {
		t.Fatalf("unknown decision returned result %+v", result)
	}
	requireCode(t, err, diagnostic.LookupError)
}
