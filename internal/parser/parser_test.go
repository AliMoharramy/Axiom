package parser

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/AliMoharramy/Axiom/internal/ast"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/source"
	"github.com/AliMoharramy/Axiom/internal/token"
)

func TestParsesFunctionDecisionAndExpressionPrecedence(t *testing.T) {
	program := parseOK(t, `fn f(amount: Int, identity: Evidence<Bool>) -> Int {
	let n: Int = 1 + 2 * 3;
	if amount > 0 { return n; } else { return -n; }
}
decision d(identity: Evidence<Bool>) {
	when identity is unknown { review because "missing"; }
	otherwise { allow because "ok"; }
}`)
	if len(program.Declarations) != 2 {
		t.Fatalf("got %d declarations", len(program.Declarations))
	}
	function, ok := program.Declarations[0].(*ast.FunctionDecl)
	if !ok {
		t.Fatalf("first declaration is %T", program.Declarations[0])
	}
	if len(function.Parameters) != 2 || function.Result.Kind != ast.IntType {
		t.Fatalf("unexpected function signature: %+v", function)
	}
	let, ok := function.Body.Statements[0].(*ast.LetStmt)
	if !ok {
		t.Fatalf("first statement is %T", function.Body.Statements[0])
	}
	sum, ok := let.Initializer.(*ast.BinaryExpr)
	if !ok || sum.Operator != token.Plus {
		t.Fatalf("initializer root = %#v, want addition", let.Initializer)
	}
	product, ok := sum.Right.(*ast.BinaryExpr)
	if !ok || product.Operator != token.Star {
		t.Fatalf("addition right operand = %#v, want multiplication", sum.Right)
	}
	decision, ok := program.Declarations[1].(*ast.DecisionDecl)
	if !ok || len(decision.Rules) != 1 || decision.Fallback.Kind != ast.AllowOutcome {
		t.Fatalf("unexpected decision declaration: %#v", program.Declarations[1])
	}
	if _, ok := decision.Rules[0].Condition.(*ast.UnknownPredicateExpr); !ok {
		t.Fatalf("decision guard = %T, want unknown predicate", decision.Rules[0].Condition)
	}
}

func TestParsesExistingWithdrawalExample(t *testing.T) {
	input, err := os.ReadFile("../../examples/withdrawal.ax")
	if err != nil {
		t.Fatal(err)
	}
	program := parseOK(t, string(input))
	if len(program.Declarations) == 0 {
		t.Fatal("withdrawal example produced no declarations")
	}
}

func TestOperatorAssociativity(t *testing.T) {
	program := parseOK(t, `fn f() -> Int { return 10 - 3 - 2; }`)
	function := program.Declarations[0].(*ast.FunctionDecl)
	ret := function.Body.Statements[0].(*ast.ReturnStmt)
	outer, ok := ret.Value.(*ast.BinaryExpr)
	if !ok || outer.Operator != token.Minus {
		t.Fatalf("return expression = %#v", ret.Value)
	}
	if _, ok := outer.Left.(*ast.BinaryExpr); !ok {
		t.Fatalf("left operand = %T, want left-associated subtraction", outer.Left)
	}
	if _, ok := outer.Right.(*ast.LiteralExpr); !ok {
		t.Fatalf("right operand = %T, want literal", outer.Right)
	}
}

func TestNonChainableComparisonAndEquality(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		wantError  bool
	}{
		{name: "comparison chain", expression: `1 < 2 < 3`, wantError: true},
		{name: "equality chain", expression: `1 == 2 != 3`, wantError: true},
		{name: "unknown predicate chain", expression: `x is unknown is unknown`, wantError: true},
		{name: "parenthesized comparison", expression: `(1 < 2) == true`},
		{name: "comparison then equality", expression: `1 < 2 == true`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse(source.New("chain.ax", `fn f() -> Bool { return `+test.expression+`; }`))
			if test.wantError {
				assertDiagnostic(t, err, diagnostic.SyntaxError)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestEvidenceAccessAndFunctionCallsAreParsed(t *testing.T) {
	program := parseOK(t, `fn valueOf(x: Evidence<Bool>) -> Bool { return x.value; }
fn isMissing(x: Evidence<Bool>) -> Bool { return x is unknown; }
fn call() -> Int { return valueOf(true) == true; }`)
	function := program.Declarations[0].(*ast.FunctionDecl)
	ret := function.Body.Statements[0].(*ast.ReturnStmt)
	if _, ok := ret.Value.(*ast.EvidenceValueExpr); !ok {
		t.Fatalf("evidence access node = %T", ret.Value)
	}
	predicate := program.Declarations[1].(*ast.FunctionDecl).Body.Statements[0].(*ast.ReturnStmt)
	if _, ok := predicate.Value.(*ast.UnknownPredicateExpr); !ok {
		t.Fatalf("unknown predicate node = %T", predicate.Value)
	}
	callExpr := program.Declarations[2].(*ast.FunctionDecl).Body.Statements[0].(*ast.ReturnStmt).Value
	binary, ok := callExpr.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("call result expression = %T", callExpr)
	}
	if _, ok := binary.Left.(*ast.CallExpr); !ok {
		t.Fatalf("left expression = %T, want function call", binary.Left)
	}
}

func TestUnknownPredicateSpanIncludesItsOperand(t *testing.T) {
	input := "decision d(x: Evidence<Bool>) { when x is unknown { allow because \"ok\"; } otherwise { deny because \"fallback\"; } }"
	program := parseOK(t, input)
	decision := program.Declarations[0].(*ast.DecisionDecl)
	span := decision.Rules[0].Condition.SourceSpan()
	wantStart := strings.Index(input, "when x is unknown") + len("when ")
	wantEnd := wantStart + len("x is unknown")
	if span.Start != wantStart || span.End != wantEnd {
		t.Fatalf("unknown predicate span = %+v, want [%d,%d)", span, wantStart, wantEnd)
	}
}

func TestFrontendDiagnostics(t *testing.T) {
	tests := []struct {
		name string
		text string
		code string
	}{
		{
			name: "missing fallback",
			text: `decision d() { when true { allow because "ok"; } }`,
			code: diagnostic.SyntaxError,
		},
		{
			name: "trailing input",
			text: `fn f() -> Int { return 1; } unexpected`,
			code: diagnostic.SyntaxError,
		},
		{
			name: "malformed declaration",
			text: `fn f( -> Int { return 1; }`,
			code: diagnostic.SyntaxError,
		},
		{
			name: "integer overflow",
			text: `fn f() -> Int { return 9223372036854775808; }`,
			code: diagnostic.LexicalError,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse(source.New("bad.ax", test.text))
			assertDiagnostic(t, err, test.code)
		})
	}
}

func TestFrontendConformanceFragmentsBeforeSemanticChecking(t *testing.T) {
	validFragments := []string{
		`fn f() -> Int { return 2 + 3 * 4; }`,
		`fn f() -> Int { return -7 / 3; }`,
		`fn f(x: Evidence<Bool>) -> Bool { if x is unknown { return false; } else { return x.value; } }`,
		`fn f() -> Bool { return x.value; }`,
		`fn f() -> Bool { return Known(true); }`,
		`fn f() -> Int { let a = 1; let a = 2; return a; }`,
		`fn f() -> Int { return 1; return 2; }`,
	}
	for _, fragment := range validFragments {
		if _, err := Parse(source.New("conformance.ax", fragment)); err != nil {
			t.Errorf("frontend rejected syntactically valid fragment %q: %v", fragment, err)
		}
	}
	_, err := Parse(source.New("conformance.ax", `fn f() -> Int { return 9223372036854775808; }`))
	assertDiagnostic(t, err, diagnostic.LexicalError)
	_, err = Parse(source.New("conformance.ax", `decision d() { when true { allow because "ok"; } }`))
	assertDiagnostic(t, err, diagnostic.SyntaxError)
}

func TestSourceSpansCoverNodes(t *testing.T) {
	input := `fn f() -> Int { return 1; }`
	program := parseOK(t, input)
	function := program.Declarations[0].(*ast.FunctionDecl)
	if function.Span.Start != 0 || function.Span.End != len(input) {
		t.Fatalf("function span = %+v", function.Span)
	}
	if function.Body.Span.Start <= function.Span.Start || function.Body.Span.End != function.Span.End {
		t.Fatalf("body span = %+v", function.Body.Span)
	}
}

func TestResourceLimits(t *testing.T) {
	t.Run("source size", func(t *testing.T) {
		_, err := Parse(source.New("large.ax", strings.Repeat(" ", source.MaxSourceBytes+1)))
		assertDiagnostic(t, err, diagnostic.LimitError)
	})
	t.Run("declaration count", func(t *testing.T) {
		text := strings.Repeat(`fn f() -> Unit {}`, source.MaxDeclarations)
		if _, err := Parse(source.New("max.ax", text)); err != nil {
			t.Fatalf("exact declaration limit rejected: %v", err)
		}
		_, err := Parse(source.New("large.ax", text+`fn g() -> Unit {}`))
		assertDiagnostic(t, err, diagnostic.LimitError)
	})
	t.Run("parameter count", func(t *testing.T) {
		parameters := make([]string, source.MaxParameters)
		for i := range parameters {
			parameters[i] = "p" + strings.Repeat("x", i+1) + ": Int"
		}
		text := `fn f(` + strings.Join(parameters, ", ") + `) -> Unit {}`
		if _, err := Parse(source.New("max.ax", text)); err != nil {
			t.Fatalf("exact parameter limit rejected: %v", err)
		}
		tooMany := append(parameters, "extra: Int")
		_, err := Parse(source.New("large.ax", `fn f(`+strings.Join(tooMany, ", ")+`) -> Unit {}`))
		assertDiagnostic(t, err, diagnostic.LimitError)
	})
	t.Run("syntax nesting", func(t *testing.T) {
		// Program, function, block, return and literal occupy five levels.
		accepted := `fn f() -> Int { return ` + strings.Repeat("(", source.MaxNestingDepth-5) + "1" +
			strings.Repeat(")", source.MaxNestingDepth-5) + `; }`
		if _, err := Parse(source.New("max.ax", accepted)); err != nil {
			t.Fatalf("depth at the inclusive limit rejected: %v", err)
		}
		rejected := `fn f() -> Int { return ` + strings.Repeat("(", source.MaxNestingDepth-4) + "1" +
			strings.Repeat(")", source.MaxNestingDepth-4) + `; }`
		_, err := Parse(source.New("deep.ax", rejected))
		assertDiagnostic(t, err, diagnostic.LimitError)

		// Also exercise the early syntax-recursion guard.
		deepGroups := `fn f() -> Int { return ` + strings.Repeat("(", source.MaxNestingDepth+1) +
			"1" + strings.Repeat(")", source.MaxNestingDepth+1) + `; }`
		_, err = Parse(source.New("deep-groups.ax", deepGroups))
		assertDiagnostic(t, err, diagnostic.LimitError)

		deepBlocks := "fn f() -> Unit {" + strings.Repeat("if true {", source.MaxNestingDepth) +
			strings.Repeat("}", source.MaxNestingDepth) + "}"
		_, err = Parse(source.New("deep-blocks.ax", deepBlocks))
		assertDiagnostic(t, err, diagnostic.LimitError)
	})
	t.Run("left-associative AST depth", func(t *testing.T) {
		expression := strings.TrimSuffix(strings.Repeat("1 + ", source.MaxNestingDepth+1), " + ")
		_, err := Parse(source.New("deep.ax", `fn f() -> Int { return `+expression+`; }`))
		assertDiagnostic(t, err, diagnostic.LimitError)
	})
}

func FuzzParserDoesNotPanic(f *testing.F) {
	for _, seed := range []string{
		`fn f() -> Int { return 1 + 2 * 3; }`,
		`decision d() { otherwise { deny because "fallback"; } }`,
		`fn f() -> Bool { return x is unknown; }`,
		`fn f() -> Int { return (((;`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > source.MaxSourceBytes+1 {
			t.Skip()
		}
		_, _ = Parse(source.New("fuzz.ax", string(input)))
	})
}

func parseOK(t *testing.T, input string) *ast.Program {
	t.Helper()
	program, err := Parse(source.New("test.ax", input))
	if err != nil {
		t.Fatal(err)
	}
	return program
}

func assertDiagnostic(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s diagnostic", code)
	}
	var got *diagnostic.Diagnostic
	if !errors.As(err, &got) {
		t.Fatalf("error %T is not a diagnostic: %v", err, err)
	}
	if got.Code != code {
		t.Fatalf("diagnostic code = %s, want %s: %v", got.Code, code, err)
	}
}

func TestDecisionOtherwiseOnlyStartsFallback(t *testing.T) {
	for _, input := range []string{
		`decision d() { when true otherwise { allow because "bad"; } otherwise { deny because "fallback"; } }`,
		`decision d() { when false otherwise { deny because "bad"; } otherwise { review because "fallback"; } }`,
		`decision d() { otherwise { deny because "fallback"; } when true { allow because "bad"; } }`,
		`decision d() { otherwise { deny because "fallback"; } otherwise { allow because "bad"; } }`,
	} {
		_, err := Parse(source.New("invalid.ax", input))
		assertDiagnostic(t, err, diagnostic.SyntaxError)
	}

	for _, input := range []string{
		`decision d() { otherwise { deny because "fallback"; } }`,
		`decision d() { when false { deny because "first"; } when true { allow because "second"; } otherwise { review because "fallback"; } }`,
	} {
		program := parseOK(t, input)
		decision := program.Declarations[0].(*ast.DecisionDecl)
		want := strings.Index(input, "otherwise")
		if decision.Fallback.Span.Start != want {
			t.Fatalf("fallback span starts at %d, want %d", decision.Fallback.Span.Start, want)
		}
	}
}

func TestWholeASTDepthBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name  string
		build func(int) string
	}{
		{
			name: "mixed blocks and left-associated expressions",
			build: func(extra int) string {
				return "fn f() -> Int {" + strings.Repeat("if true {", 20) +
					"return 1" + strings.Repeat(" + 1", 19+extra) + ";" +
					strings.Repeat("}", 20) + "}"
			},
		},
		{
			name: "nested calls",
			build: func(extra int) string {
				n := source.MaxNestingDepth - 5 + extra
				return "fn f() -> Int { return " + strings.Repeat("g(", n) +
					"1" + strings.Repeat(")", n) + "; }"
			},
		},
		{
			name: "left-associated expression",
			build: func(extra int) string {
				return "fn f() -> Int { return 1" +
					strings.Repeat(" + 1", source.MaxNestingDepth-5+extra) + "; }"
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parseOK(t, tc.build(0))
			_, err := Parse(source.New("too-deep.ax", tc.build(1)))
			assertDiagnostic(t, err, diagnostic.LimitError)
		})
	}

	// Both isolated limits pass; their combined tree must be rejected.
	input := "fn f() -> Int {" + strings.Repeat("if true {", 40) +
		"return 1" + strings.Repeat(" + 1", 40) + ";" +
		strings.Repeat("}", 40) + "}"
	_, err := Parse(source.New("mixed.ax", input))
	assertDiagnostic(t, err, diagnostic.LimitError)
}
