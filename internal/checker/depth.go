package checker

import (
	"github.com/AliMoharramy/Axiom/internal/ast"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/source"
)

type depthEntry struct {
	node  ast.Node
	depth int
}

func validateAST(program *ast.Program) error {
	if program == nil {
		return diagnostic.WithoutSpan(diagnostic.TypeError, "nil program")
	}
	if len(program.Declarations) == 0 {
		return diagnostic.At(diagnostic.TypeError, "program has no declarations", program.Span)
	}
	if len(program.Declarations) > source.MaxDeclarations {
		return diagnostic.At(diagnostic.LimitError, "program exceeds the 128-declaration limit", program.Span)
	}
	stack := []depthEntry{{node: program, depth: 1}}
	for len(stack) > 0 {
		last := len(stack) - 1
		entry := stack[last]
		stack = stack[:last]
		if entry.depth > source.MaxNestingDepth {
			return diagnostic.At(diagnostic.LimitError, "AST exceeds the 64-node nesting limit", entry.node.SourceSpan())
		}
		children, err := astChildren(entry.node)
		if err != nil {
			return err
		}
		for index := len(children) - 1; index >= 0; index-- {
			stack = append(stack, depthEntry{node: children[index], depth: entry.depth + 1})
		}
	}
	return nil
}

func astChildren(node ast.Node) ([]ast.Node, error) {
	var children []ast.Node
	add := func(child ast.Node) error {
		if isNilNode(child) {
			return diagnostic.At(diagnostic.TypeError, "invalid syntax tree", node.SourceSpan())
		}
		children = append(children, child)
		return nil
	}
	switch n := node.(type) {
	case *ast.Program:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil program")
		}
		for _, declaration := range n.Declarations {
			if err := add(declaration); err != nil {
				return nil, err
			}
		}
	case *ast.FunctionDecl:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil function declaration")
		}
		if len(n.Parameters) > source.MaxParameters {
			return nil, diagnostic.At(diagnostic.LimitError, "declaration exceeds the 32-parameter limit", n.NameSpan)
		}
		for _, parameter := range n.Parameters {
			if err := add(parameter); err != nil {
				return nil, err
			}
		}
		if err := add(n.Result); err != nil {
			return nil, err
		}
		if err := add(n.Body); err != nil {
			return nil, err
		}
	case *ast.DecisionDecl:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil decision declaration")
		}
		if len(n.Parameters) > source.MaxParameters {
			return nil, diagnostic.At(diagnostic.LimitError, "declaration exceeds the 32-parameter limit", n.NameSpan)
		}
		for _, parameter := range n.Parameters {
			if err := add(parameter); err != nil {
				return nil, err
			}
		}
		for _, rule := range n.Rules {
			if err := add(rule); err != nil {
				return nil, err
			}
		}
		if err := add(n.Fallback); err != nil {
			return nil, err
		}
	case ast.Parameter:
		if err := add(n.Type); err != nil {
			return nil, err
		}
	case ast.Type:
		if n.Element != nil {
			if err := add(*n.Element); err != nil {
				return nil, err
			}
		}
	case ast.Rule:
		if err := add(n.Condition); err != nil {
			return nil, err
		}
		if err := add(n.Outcome); err != nil {
			return nil, err
		}
	case *ast.Block:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil block")
		}
		for _, statement := range n.Statements {
			if err := add(statement); err != nil {
				return nil, err
			}
		}
	case *ast.LetStmt:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil let statement")
		}
		if n.Annotation != nil {
			if err := add(*n.Annotation); err != nil {
				return nil, err
			}
		}
		if err := add(n.Initializer); err != nil {
			return nil, err
		}
	case *ast.ReturnStmt:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil return statement")
		}
		if n.Value != nil {
			if err := add(n.Value); err != nil {
				return nil, err
			}
		}
	case *ast.IfStmt:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil if statement")
		}
		if err := add(n.Condition); err != nil {
			return nil, err
		}
		if err := add(n.Then); err != nil {
			return nil, err
		}
		if n.Else != nil {
			if err := add(n.Else); err != nil {
				return nil, err
			}
		}
	case *ast.UnaryExpr:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil expression")
		}
		if err := add(n.Operand); err != nil {
			return nil, err
		}
	case *ast.BinaryExpr:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil expression")
		}
		if err := add(n.Left); err != nil {
			return nil, err
		}
		if err := add(n.Right); err != nil {
			return nil, err
		}
	case *ast.CallExpr:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil expression")
		}
		for _, argument := range n.Arguments {
			if err := add(argument); err != nil {
				return nil, err
			}
		}
	case *ast.EvidenceValueExpr:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil expression")
		}
		if err := add(n.Receiver); err != nil {
			return nil, err
		}
	case *ast.GroupExpr:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil expression")
		}
		if err := add(n.Expression); err != nil {
			return nil, err
		}
	case *ast.UnknownPredicateExpr:
		if n == nil {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil expression")
		}
		if err := add(n.Operand); err != nil {
			return nil, err
		}
	case ast.Outcome, *ast.IdentifierExpr, *ast.LiteralExpr:
		if isNilNode(node) {
			return nil, diagnostic.WithoutSpan(diagnostic.TypeError, "nil syntax node")
		}
	default:
		return nil, diagnostic.At(diagnostic.TypeError, "unknown syntax node", node.SourceSpan())
	}
	return children, nil
}

func isNilNode(node ast.Node) bool {
	if node == nil {
		return true
	}
	switch value := node.(type) {
	case *ast.Program:
		return value == nil
	case *ast.FunctionDecl:
		return value == nil
	case *ast.DecisionDecl:
		return value == nil
	case *ast.Block:
		return value == nil
	case *ast.LetStmt:
		return value == nil
	case *ast.ReturnStmt:
		return value == nil
	case *ast.IfStmt:
		return value == nil
	case *ast.LiteralExpr:
		return value == nil
	case *ast.IdentifierExpr:
		return value == nil
	case *ast.UnaryExpr:
		return value == nil
	case *ast.BinaryExpr:
		return value == nil
	case *ast.CallExpr:
		return value == nil
	case *ast.EvidenceValueExpr:
		return value == nil
	case *ast.GroupExpr:
		return value == nil
	case *ast.UnknownPredicateExpr:
		return value == nil
	default:
		return false
	}
}
