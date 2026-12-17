package checker

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/AliMoharramy/Axiom/internal/ast"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/parser"
	"github.com/AliMoharramy/Axiom/internal/source"
)

func parseProgram(t *testing.T, text string) *ast.Program {
	t.Helper()
	program, err := parser.Parse(source.New("checker.ax", text))
	if err != nil {
		t.Fatalf("parse program: %v", err)
	}
	return program
}

func requireCode(t *testing.T, err error, code string) *diagnostic.Diagnostic {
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
	return got
}

func requireAccepted(t *testing.T, text string) *CheckedProgram {
	t.Helper()
	checked, err := Check(parseProgram(t, text))
	if err != nil {
		t.Fatalf("Check() rejected program: %v", err)
	}
	return checked
}

func requireRejected(t *testing.T, text, code string) *diagnostic.Diagnostic {
	t.Helper()
	_, err := Check(parseProgram(t, text))
	return requireCode(t, err, code)
}

func TestCheckAcceptsForwardCallAndDistinctEvidenceTypeNodes(t *testing.T) {
	program := parseProgram(t, `fn caller(x: Evidence<Int>) -> Int {
	if x is unknown { return 0; } else { return use(x); }
}
fn use(x: Evidence<Int>) -> Int {
	if x is unknown { return 0; } else { return x.value; }
}`)

	checked, err := Check(program)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if !checked.IsChecked() {
		t.Fatal("successful result is not marked checked")
	}
	copy := checked.Program()
	if copy == nil || copy == program {
		t.Fatal("Program() must return a defensive copy")
	}
	copy.Declarations = nil
	if got := len(checked.Program().Declarations); got != 2 {
		t.Fatalf("mutating returned AST changed checked program: declarations = %d", got)
	}
	copy = checked.Program()
	copy.Declarations[0].(*ast.FunctionDecl).Name = "changed"
	if got := checked.Program().Declarations[0].(*ast.FunctionDecl).Name; got != "caller" {
		t.Fatalf("mutating a copied declaration changed checked program: name = %q", got)
	}
}

func TestCheckRejectsDuplicateAndUndefinedNames(t *testing.T) {
	tests := []struct {
		name string
		text string
		code string
	}{
		{
			name: "duplicate function and decision namespace",
			text: `fn same() -> Unit { return; } decision same() { otherwise { allow because "ok"; } }`,
			code: diagnostic.NameError,
		},
		{
			name: "undefined local",
			text: `fn f() -> Int { return missing; }`,
			code: diagnostic.NameError,
		},
		{
			name: "undefined function",
			text: `fn f() -> Int { return missing(); }`,
			code: diagnostic.NameError,
		},
		{
			name: "decision cannot be called",
			text: `decision d() { otherwise { allow because "ok"; } } fn f() -> Int { return d(); }`,
			code: diagnostic.NameError,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Check(parseProgram(t, test.text))
			requireCode(t, err, test.code)
		})
	}
}

func TestCheckRequiresExactTypes(t *testing.T) {
	_, err := Check(parseProgram(t, `fn f() -> Int { return true; }`))
	diagnostic := requireCode(t, err, diagnostic.TypeError)
	if diagnostic.Span == nil || diagnostic.Span.Start >= diagnostic.Span.End {
		t.Fatalf("type diagnostic has no nonempty source span: %+v", diagnostic)
	}
}

func TestSupportedOperatorTypeMatrix(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{"addition", `fn f() -> Int { return 1 + 2; }`},
		{"subtraction", `fn f() -> Int { return 1 - 2; }`},
		{"multiplication", `fn f() -> Int { return 1 * 2; }`},
		{"division", `fn f() -> Int { return 1 / 2; }`},
		{"unary negation", `fn f() -> Int { return -1; }`},
		{"less than", `fn f() -> Bool { return 1 < 2; }`},
		{"less or equal", `fn f() -> Bool { return 1 <= 2; }`},
		{"greater than", `fn f() -> Bool { return 1 > 2; }`},
		{"greater or equal", `fn f() -> Bool { return 1 >= 2; }`},
		{"Int equality", `fn f() -> Bool { return 1 == 2; }`},
		{"Int inequality", `fn f() -> Bool { return 1 != 2; }`},
		{"Bool equality", `fn f() -> Bool { return true == false; }`},
		{"Bool inequality", `fn f() -> Bool { return true != false; }`},
		{"Text equality", `fn f() -> Bool { return "a" == "b"; }`},
		{"Text inequality", `fn f() -> Bool { return "a" != "b"; }`},
		{"logical not", `fn f() -> Bool { return !true; }`},
		{"logical and", `fn f() -> Bool { return true && false; }`},
		{"logical or", `fn f() -> Bool { return true || false; }`},
		{"unknown Int evidence", `fn f(e: Evidence<Int>) -> Bool { return e is unknown; }`},
		{"unknown Bool evidence", `fn f(e: Evidence<Bool>) -> Bool { return e is unknown; }`},
		{"unknown Text evidence", `fn f(e: Evidence<Text>) -> Bool { return e is unknown; }`},
		{"Int evidence value", `fn f(e: Evidence<Int>) -> Int { if e is unknown { return 0; } else { return e.value; } }`},
		{"Bool evidence value", `fn f(e: Evidence<Bool>) -> Bool { if e is unknown { return false; } else { return e.value; } }`},
		{"Text evidence value", `fn f(e: Evidence<Text>) -> Text { if e is unknown { return ""; } else { return e.value; } }`},
		{"Unit bare return", `fn f() -> Unit { return; }`},
		{"Unit returned by call", `fn unit() -> Unit { return; } fn f() -> Unit { return unit(); }`},
		{"accepted withdrawal example", readExample(t)},
		{"L03 logical expression is checked without evaluation", `fn f() -> Bool { return false && (1 / 0 == 0); }`},
		{"L12 division by zero remains a runtime concern", `decision d() { when 1 / 0 == 0 { allow because "ok"; } otherwise { deny because "fallback"; } }`},
		{"L16 arithmetic overflow remains a runtime concern", `decision d() { when 9223372036854775807 + 1 > 0 { allow because "ok"; } otherwise { deny because "fallback"; } }`},
		{"existing evidence can be returned unchanged", `fn id(e: Evidence<Bool>) -> Evidence<Bool> { return e; }`},
		{"fallback-only decision", `decision d() { otherwise { allow because "fallback"; } }`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requireAccepted(t, test.text)
		})
	}
}

func TestUnsupportedTypeCombinations(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{"Text concatenation", `fn f() -> Text { return "a" + "b"; }`},
		{"mixed equality", `fn f() -> Bool { return 1 == true; }`},
		{"Evidence equality", `fn f(e: Evidence<Int>) -> Bool { return e == e; }`},
		{"Unit equality", `fn u() -> Unit { return; } fn f() -> Bool { return u() == u(); }`},
		{"Bool arithmetic", `fn f() -> Int { return true + false; }`},
		{"Bool comparison", `fn f() -> Bool { return true < false; }`},
		{"integer logical not", `fn f() -> Bool { return !1; }`},
		{"integer logical and", `fn f() -> Bool { return 1 && 2; }`},
		{"integer logical or", `fn f() -> Bool { return 1 || 2; }`},
		{"scalar unknown predicate", `fn f() -> Bool { return 1 is unknown; }`},
		{"scalar value access", `fn f(x: Int) -> Int { return x.value; }`},
		{"scalar to evidence conversion", `fn f() -> Evidence<Bool> { return true; }`},
		{"annotation mismatch", `fn f() -> Int { let n: Bool = 1; return n; }`},
		{"argument mismatch", `fn take(x: Int) -> Int { return x; } fn f() -> Int { return take(true); }`},
		{"return mismatch", `fn f() -> Int { return true; }`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requireRejected(t, test.text, diagnostic.TypeError)
		})
	}
}

func readExample(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../../examples/withdrawal.ax")
	if err != nil {
		t.Fatalf("read withdrawal example: %v", err)
	}
	return string(data)
}

func TestBindingsAndCallsUseLexicalAndGlobalNamespaces(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{"nested shadowing", `fn f(x: Int) -> Int { if true { let x = true; } return x; }`},
		{"initializer resolves outer binding", `fn f(x: Int) -> Int { if true { let x = x; return x; } else { return x; } }`},
		{"call resolves function despite local shadow", `fn f() -> Int { return 2; } fn caller() -> Int { let f = true; return f(); }`},
		{"inferred local type", `fn f() -> Int { let x = 1; return x; }`},
		{"exact annotated local type", `fn f() -> Int { let x: Int = 1; return x; }`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requireAccepted(t, test.text)
		})
	}

	rejected := []struct {
		name string
		text string
		code string
	}{
		{"duplicate parameter", `fn f(x: Int, x: Bool) -> Int { return 1; }`, diagnostic.NameError},
		{"duplicate local", `fn f() -> Int { let x = 1; let x = 2; return x; }`, diagnostic.NameError},
		{"function body shares parameter scope", `fn f(x: Int) -> Int { let x = 2; return x; }`, diagnostic.NameError},
		{"initializer cannot see its own new binding", `fn f() -> Int { let x = x; return x; }`, diagnostic.NameError},
		{"nested local does not escape", `fn f() -> Int { if true { let x = 1; } return x; }`, diagnostic.NameError},
		{"wrong argument count", `fn take(x: Int) -> Int { return x; } fn f() -> Int { return take(); }`, diagnostic.TypeError},
		{"forward call checks argument type", `fn caller() -> Int { return later(true); } fn later(x: Int) -> Int { return x; }`, diagnostic.TypeError},
		{"evidence forgery call", `fn f() -> Evidence<Bool> { return Known(true); }`, diagnostic.NameError},
		{"Unit parameter", `fn f(x: Unit) -> Int { return 1; }`, diagnostic.TypeError},
		{"Unit decision parameter", `decision d(x: Unit) { otherwise { allow because "ok"; } }`, diagnostic.TypeError},
	}
	for _, test := range rejected {
		t.Run(test.name, func(t *testing.T) {
			requireRejected(t, test.text, test.code)
		})
	}
}

func TestEvidenceRefinementIsConservativeAndBindingBased(t *testing.T) {
	accepted := []struct {
		name string
		text string
	}{
		{"parenthesized exact predicate", `fn f(e: Evidence<Bool>) -> Bool { if ((e is unknown)) { return false; } else { return e.value; } }`},
		{"decision fallthrough", `decision d(e: Evidence<Bool>) { when e is unknown { review because "missing"; } when e.value == false { deny because "false"; } otherwise { allow because "known"; } }`},
		{"ordered fallthrough accumulates facts", `decision d(a: Evidence<Bool>, b: Evidence<Bool>) { when a is unknown { review because "a missing"; } when b is unknown { review because "b missing"; } when a.value && b.value { allow because "both known"; } otherwise { deny because "false"; } }`},
		{"incoming fact survives nested scope", `fn f(e: Evidence<Int>) -> Int { if e is unknown { return 0; } else { if true { let n = e.value; } return e.value; } }`},
		{"all rule guards and outcomes checked", `decision d(x: Int) { when x > 0 { allow because "positive"; } when x < 0 { deny because "negative"; } otherwise { review because "zero"; } }`},
	}
	for _, test := range accepted {
		t.Run(test.name, func(t *testing.T) {
			requireAccepted(t, test.text)
		})
	}

	rejected := []struct {
		name string
		text string
		code string
	}{
		{"unchecked parameter access", `fn f(e: Evidence<Bool>) -> Bool { return e.value; }`, diagnostic.EvidenceError},
		{"true branch gets no new fact", `fn f(e: Evidence<Bool>) -> Bool { if e is unknown { return e.value; } else { return false; } }`, diagnostic.EvidenceError},
		{"if join gets no new fact", `fn f(e: Evidence<Bool>) -> Bool { if e is unknown { return false; } return e.value; }`, diagnostic.EvidenceError},
		{"alias does not inherit fact", `fn f(e: Evidence<Bool>) -> Bool { if e is unknown { return false; } else { let alias = e; return alias.value; } }`, diagnostic.EvidenceError},
		{"predicate alias does not refine", `fn f(e: Evidence<Bool>) -> Bool { let missing = e is unknown; if missing { return false; } else { return e.value; } }`, diagnostic.EvidenceError},
		{"shadow does not inherit fact", `fn f(e: Evidence<Bool>) -> Bool { if e is unknown { return false; } else { let e: Evidence<Bool> = e; return e.value; } }`, diagnostic.EvidenceError},
		{"negation does not refine", `fn f(e: Evidence<Bool>) -> Bool { if !(e is unknown) { return e.value; } else { return false; } }`, diagnostic.EvidenceError},
		{"conjunction does not refine", `fn f(e: Evidence<Bool>) -> Bool { if (e is unknown) && true { return false; } else { return e.value; } }`, diagnostic.EvidenceError},
		{"disjunction does not refine", `fn f(e: Evidence<Bool>) -> Bool { if (e is unknown) || false { return false; } else { return e.value; } }`, diagnostic.EvidenceError},
		{"function call does not refine caller", `fn missing(e: Evidence<Bool>) -> Bool { return e is unknown; } fn f(e: Evidence<Bool>) -> Bool { if missing(e) { return false; } else { return e.value; } }`, diagnostic.EvidenceError},
	}
	for _, test := range rejected {
		t.Run(test.name, func(t *testing.T) {
			requireRejected(t, test.text, test.code)
		})
	}
}

func TestFunctionReturnPathsAndUnreachableStatements(t *testing.T) {
	accepted := []struct {
		name string
		text string
	}{
		{"both if branches return", `fn f(flag: Bool) -> Int { if flag { return 1; } else { return 2; } }`},
		{"nested complete branches return", `fn f(a: Bool, b: Bool) -> Int { if a { if b { return 1; } else { return 2; } } else { return 3; } }`},
		{"Unit expression return", `fn u() -> Unit { return; } fn f() -> Unit { return u(); }`},
		{"Unit explicit return after conditional", `fn f(flag: Bool) -> Unit { if flag { return; } return; }`},
	}
	for _, test := range accepted {
		t.Run(test.name, func(t *testing.T) {
			requireAccepted(t, test.text)
		})
	}

	rejected := []struct {
		name string
		text string
		code string
	}{
		{"missing return in Unit function", `fn f() -> Unit {}`, diagnostic.FlowError},
		{"incomplete if", `fn f(flag: Bool) -> Int { if flag { return 1; } }`, diagnostic.FlowError},
		{"one branch falls through", `fn f(flag: Bool) -> Int { if flag { return 1; } else { let x = 2; } }`, diagnostic.FlowError},
		{"unreachable after return", `fn f() -> Int { return 1; return 2; }`, diagnostic.FlowError},
		{"unreachable after terminating if", `fn f(flag: Bool) -> Int { if flag { return 1; } else { return 2; } return 3; }`, diagnostic.FlowError},
		{"bare return from Int", `fn f() -> Int { return; }`, diagnostic.TypeError},
		{"non-Bool if guard", `fn f() -> Int { if 1 { return 1; } else { return 2; } }`, diagnostic.TypeError},
		{"constant branch does not hide type error", `fn f() -> Int { if true { return 1; } else { return true; } }`, diagnostic.TypeError},
		{"decision checks later constant-false rule", `decision d() { when true { allow because "first"; } when 1 { deny because "later"; } otherwise { review because "fallback"; } }`, diagnostic.TypeError},
	}
	for _, test := range rejected {
		t.Run(test.name, func(t *testing.T) {
			requireRejected(t, test.text, test.code)
		})
	}
}

func TestFunctionCallGraphRejectsEveryCycle(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{"direct recursion", `fn f() -> Int { return f(); }`},
		{"indirect recursion", `fn a() -> Int { return b(); } fn b() -> Int { return a(); }`},
		{"cycle in unused declarations and constant branch", `fn a() -> Int { if false { return b(); } else { return 1; } } fn b() -> Int { return a(); }`},
		{"cycle from decision-only reachable function", `fn a() -> Bool { return b(); } fn b() -> Bool { return a(); } decision d() { when a() { allow because "yes"; } otherwise { deny because "no"; } }`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requireRejected(t, test.text, diagnostic.FlowError)
		})
	}
}

func TestDecisionValidationAndStableDiagnostics(t *testing.T) {
	for _, outcome := range []string{"allow", "deny", "review"} {
		t.Run(outcome, func(t *testing.T) {
			requireAccepted(t, `decision d(flag: Bool) { when flag { `+outcome+` because "reason"; } otherwise { review because "fallback"; } }`)
		})
	}

	rejected := []struct {
		name string
		text string
		code string
	}{
		{"non-Bool guard", `decision d() { when 1 { allow because "ok"; } otherwise { deny because "no"; } }`, diagnostic.TypeError},
		{"unchecked evidence in decision guard", `decision d(e: Evidence<Bool>) { when e.value { allow because "ok"; } otherwise { deny because "no"; } }`, diagnostic.EvidenceError},
		{"empty reason", `decision d() { otherwise { allow because ""; } }`, diagnostic.ReasonError},
		{"whitespace reason", `decision d() { otherwise { deny because " \t\n "; } }`, diagnostic.ReasonError},
		{"duplicate decision parameter", `decision d(x: Int, x: Bool) { otherwise { allow because "ok"; } }`, diagnostic.NameError},
	}
	for _, test := range rejected {
		t.Run(test.name, func(t *testing.T) {
			requireRejected(t, test.text, test.code)
		})
	}

	input := `fn f() -> Int { return "sensitive-literal"; }`
	first := requireCode(t, checkText(input), diagnostic.TypeError)
	second := requireCode(t, checkText(input), diagnostic.TypeError)
	if first.Message != second.Message || first.Span == nil || second.Span == nil || *first.Span != *second.Span {
		t.Fatalf("diagnostics are unstable: first=%+v second=%+v", first, second)
	}
	if strings.Contains(first.Message, "sensitive-literal") {
		t.Fatalf("diagnostic exposed source literal: %q", first.Message)
	}
	wantStart := strings.Index(input, `"sensitive-literal"`)
	if first.Span.Start != wantStart || first.Span.End != wantStart+len(`"sensitive-literal"`) {
		t.Fatalf("diagnostic span = %+v, want [%d,%d)", first.Span, wantStart, wantStart+len(`"sensitive-literal"`))
	}
}

func checkText(input string) error {
	program, err := parser.Parse(source.New("diagnostic.ax", input))
	if err != nil {
		return err
	}
	_, err = Check(program)
	return err
}

func TestCheckerStaticDepthAndASTTypeValidation(t *testing.T) {
	base := parseProgram(t, `fn f() -> Int { return 1; }`)
	function := base.Declarations[0].(*ast.FunctionDecl)
	ret := function.Body.Statements[0].(*ast.ReturnStmt)
	for range source.MaxNestingDepth - 5 {
		ret.Value = &ast.GroupExpr{Expression: ret.Value, Span: ret.Value.SourceSpan()}
	}
	requireDirectAccepted(t, base)

	tooDeep := cloneProgram(base)
	function = tooDeep.Declarations[0].(*ast.FunctionDecl)
	ret = function.Body.Statements[0].(*ast.ReturnStmt)
	ret.Value = &ast.GroupExpr{Expression: ret.Value, Span: ret.Value.SourceSpan()}
	_, err := Check(tooDeep)
	requireCode(t, err, diagnostic.LimitError)

	invalidEvidence := parseProgram(t, `fn f(x: Int) -> Int { return x; }`)
	parameter := &invalidEvidence.Declarations[0].(*ast.FunctionDecl).Parameters[0]
	unit := ast.Type{Kind: ast.UnitType, Span: parameter.Type.Span}
	parameter.Type = ast.Type{Kind: ast.EvidenceType, Element: &unit, Span: parameter.Type.Span}
	_, err = Check(invalidEvidence)
	requireCode(t, err, diagnostic.TypeError)

	invalidReturn := parseProgram(t, `fn f() -> Int { return 1; }`)
	returnType := ast.Type{Kind: ast.EvidenceType, Element: &ast.Type{Kind: ast.EvidenceType}}
	invalidReturn.Declarations[0].(*ast.FunctionDecl).Result = returnType
	_, err = Check(invalidReturn)
	requireCode(t, err, diagnostic.TypeError)

	tooManyDeclarations := parseProgram(t, `fn f() -> Unit { return; }`)
	for len(tooManyDeclarations.Declarations) <= source.MaxDeclarations {
		tooManyDeclarations.Declarations = append(tooManyDeclarations.Declarations, cloneDeclaration(tooManyDeclarations.Declarations[0]))
	}
	_, err = Check(tooManyDeclarations)
	requireCode(t, err, diagnostic.LimitError)

	tooManyParameters := parseProgram(t, `fn f() -> Unit { return; }`)
	extraParameter := ast.Parameter{Name: "extra", Type: ast.Type{Kind: ast.IntType}}
	for len(tooManyParameters.Declarations[0].(*ast.FunctionDecl).Parameters) <= source.MaxParameters {
		tooManyParameters.Declarations[0].(*ast.FunctionDecl).Parameters = append(tooManyParameters.Declarations[0].(*ast.FunctionDecl).Parameters, extraParameter)
	}
	_, err = Check(tooManyParameters)
	requireCode(t, err, diagnostic.LimitError)

	tooLongReason := parseProgram(t, `decision d() { otherwise { allow because "ok"; } }`)
	tooLongReason.Declarations[0].(*ast.DecisionDecl).Fallback.Reason = strings.Repeat("x", source.MaxDecodedTextBytes+1)
	_, err = Check(tooLongReason)
	requireCode(t, err, diagnostic.LimitError)

	tooLongText := parseProgram(t, `fn f() -> Text { return "ok"; }`)
	ret = tooLongText.Declarations[0].(*ast.FunctionDecl).Body.Statements[0].(*ast.ReturnStmt)
	ret.Value.(*ast.LiteralExpr).Value = strings.Repeat("x", source.MaxDecodedTextBytes+1)
	_, err = Check(tooLongText)
	requireCode(t, err, diagnostic.LimitError)
}

func requireDirectAccepted(t *testing.T, program *ast.Program) {
	t.Helper()
	if _, err := Check(program); err != nil {
		t.Fatalf("Check() rejected AST at inclusive depth limit: %v", err)
	}
}

func TestCheckedProgramZeroValueCannotBeUsed(t *testing.T) {
	var unchecked CheckedProgram
	if unchecked.IsChecked() {
		t.Fatal("zero-value CheckedProgram reports success")
	}
	if unchecked.Program() != nil {
		t.Fatal("zero-value CheckedProgram exposes a program")
	}
}

func FuzzCheckParsedProgram(f *testing.F) {
	f.Add([]byte(`fn f() -> Int { return 1; }`))
	f.Add([]byte(`decision d(e: Evidence<Bool>) { when e is unknown { review because "missing"; } otherwise { allow because "known"; } }`))
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > source.MaxSourceBytes {
			return
		}
		program, err := parser.Parse(source.New("checker-fuzz.ax", string(input)))
		if err != nil {
			return
		}
		_, _ = Check(program)
	})
}
