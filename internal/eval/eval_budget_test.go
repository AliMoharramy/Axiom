package eval_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/AliMoharramy/Axiom/internal/ast"
	"github.com/AliMoharramy/Axiom/internal/checker"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/eval"
	"github.com/AliMoharramy/Axiom/internal/trace"
)

func TestActiveCallLimitBoundary(t *testing.T) {
	for _, test := range []struct {
		depth   int
		wantErr bool
	}{
		{depth: 32},
		{depth: 33, wantErr: true},
	} {
		t.Run(fmt.Sprintf("depth_%d", test.depth), func(t *testing.T) {
			result, err := run(t, callChain(test.depth), "d", `{}`)
			if test.wantErr {
				if result != nil {
					t.Fatalf("over-limit call chain returned result %+v", result)
				}
				requireCode(t, err, diagnostic.EvaluationLimitError)
				return
			}
			if err != nil || result == nil || result.Outcome != trace.Allow {
				t.Fatalf("exact call limit result = %+v, %v", result, err)
			}
		})
	}
}

func TestEvaluationStepLimitInclusiveBoundary(t *testing.T) {
	accepted := checkedStepProgram(t, 4997, true)
	result, err := eval.Evaluate(accepted, "d", nil)
	if err != nil || result == nil || result.Outcome != trace.Allow {
		t.Fatalf("exact 10000-step program result = %+v, %v", result, err)
	}

	rejected := checkedStepProgram(t, 4998, false)
	result, err = eval.Evaluate(rejected, "d", nil)
	if result != nil {
		t.Fatalf("10001-step program returned partial result %+v", result)
	}
	requireCode(t, err, diagnostic.EvaluationLimitError)
}

func TestAcyclicRepeatedCallsExhaustEvaluationBudget(t *testing.T) {
	const depth = 8
	const fanout = 4
	var text strings.Builder
	for level := 0; level < depth; level++ {
		fmt.Fprintf(&text, "fn f%d() -> Bool { return ", level)
		child := fmt.Sprintf("f%d()", level+1)
		text.WriteString(strings.TrimSuffix(strings.Repeat(child+" && ", fanout), " && "))
		text.WriteString("; }\n")
	}
	fmt.Fprintf(&text, "fn f%d() -> Bool { return true; }\n", depth)
	text.WriteString(`decision d() { when f0() { allow because "too much work"; } otherwise { deny because "fallback"; } }`)
	result, err := run(t, text.String(), "d", `{}`)
	if result != nil {
		t.Fatalf("over-budget repeated call tree returned result %+v", result)
	}
	requireCode(t, err, diagnostic.EvaluationLimitError)
}

func callChain(depth int) string {
	var text strings.Builder
	for index := 0; index < depth-1; index++ {
		fmt.Fprintf(&text, "fn f%d() -> Bool { return f%d(); }\n", index, index+1)
	}
	fmt.Fprintf(&text, "fn f%d() -> Bool { return true; }\n", depth-1)
	text.WriteString(`decision d() { when f0() { allow because "within limit"; } otherwise { deny because "fallback"; } }`)
	return text.String()
}

func checkedStepProgram(t *testing.T, letCount int, groupCall bool) *checker.CheckedProgram {
	t.Helper()
	statements := make([]ast.Statement, 0, letCount+1)
	for index := 0; index < letCount; index++ {
		statements = append(statements, &ast.LetStmt{
			Name:        fmt.Sprintf("v%d", index),
			Initializer: &ast.LiteralExpr{Value: int64(index), Kind: ast.IntType},
		})
	}
	statements = append(statements, &ast.ReturnStmt{Value: &ast.LiteralExpr{Value: true, Kind: ast.BoolType}})
	function := &ast.FunctionDecl{
		Name:   "many",
		Result: ast.Type{Kind: ast.BoolType},
		Body:   &ast.Block{Statements: statements},
	}
	var condition ast.Expression = &ast.CallExpr{Callee: "many"}
	if groupCall {
		condition = &ast.GroupExpr{Expression: condition}
	}
	decision := &ast.DecisionDecl{
		Name: "d",
		Rules: []ast.Rule{{
			Condition: condition,
			Outcome:   ast.Outcome{Kind: ast.AllowOutcome, Reason: "exact budget"},
		}},
		Fallback: ast.Outcome{Kind: ast.DenyOutcome, Reason: "fallback"},
	}
	checked, err := checker.Check(&ast.Program{Declarations: []ast.Declaration{function, decision}})
	if err != nil {
		t.Fatalf("check synthetic budget program: %v", err)
	}
	return checked
}
