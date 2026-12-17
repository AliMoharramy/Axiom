package parser

import (
	"github.com/AliMoharramy/Axiom/internal/ast"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/source"
)

// validateASTDepth counts every structural AST node on a root-to-leaf
// path, with the Program at depth one. Stop before descending past the
// bound. The parser separately guards recursive syntax and expression
// construction so an oversized tree cannot exhaust the parser stack.
func validateASTDepth(node ast.Node, depth int) error {
	if depth > source.MaxNestingDepth {
		return diagnostic.At(diagnostic.LimitError, "AST exceeds the 64-node nesting limit", node.SourceSpan())
	}
	for _, child := range astChildren(node) {
		if err := validateASTDepth(child, depth+1); err != nil {
			return err
		}
	}
	return nil
}

// astChildren enumerates the syntax tree in source order. The AST is
// produced exclusively by the parser, not by untrusted callers.
func astChildren(node ast.Node) []ast.Node {
	var children []ast.Node
	switch n := node.(type) {
	case *ast.Program:
		for _, declaration := range n.Declarations {
			children = append(children, declaration)
		}
	case *ast.FunctionDecl:
		for _, parameter := range n.Parameters {
			children = append(children, parameter)
		}
		children = append(children, n.Result, n.Body)
	case *ast.DecisionDecl:
		for _, parameter := range n.Parameters {
			children = append(children, parameter)
		}
		for _, rule := range n.Rules {
			children = append(children, rule)
		}
		children = append(children, n.Fallback)
	case ast.Parameter:
		children = append(children, n.Type)
	case ast.Type:
		if n.Element != nil {
			children = append(children, *n.Element)
		}
	case ast.Rule:
		children = append(children, n.Condition, n.Outcome)
	case *ast.Block:
		for _, statement := range n.Statements {
			children = append(children, statement)
		}
	case *ast.LetStmt:
		if n.Annotation != nil {
			children = append(children, *n.Annotation)
		}
		children = append(children, n.Initializer)
	case *ast.ReturnStmt:
		if n.Value != nil {
			children = append(children, n.Value)
		}
	case *ast.IfStmt:
		children = append(children, n.Condition, n.Then)
		if n.Else != nil {
			children = append(children, n.Else)
		}
	case *ast.UnaryExpr:
		children = append(children, n.Operand)
	case *ast.BinaryExpr:
		children = append(children, n.Left, n.Right)
	case *ast.CallExpr:
		for _, argument := range n.Arguments {
			children = append(children, argument)
		}
	case *ast.EvidenceValueExpr:
		children = append(children, n.Receiver)
	case *ast.GroupExpr:
		children = append(children, n.Expression)
	case *ast.UnknownPredicateExpr:
		children = append(children, n.Operand)
	case ast.Outcome, *ast.IdentifierExpr, *ast.LiteralExpr:
		// Leaves.
	default:
		// New node kinds must explicitly define their children.
		panic("unhandled AST node in depth validation")
	}
	return children
}
