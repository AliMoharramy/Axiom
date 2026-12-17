package checker

import "github.com/AliMoharramy/Axiom/internal/ast"

func cloneProgram(program *ast.Program) *ast.Program {
	if program == nil {
		return nil
	}
	copy := *program
	copy.Declarations = make([]ast.Declaration, len(program.Declarations))
	for index, declaration := range program.Declarations {
		copy.Declarations[index] = cloneDeclaration(declaration)
	}
	return &copy
}

func cloneDeclaration(declaration ast.Declaration) ast.Declaration {
	switch node := declaration.(type) {
	case *ast.FunctionDecl:
		copy := *node
		copy.Parameters = cloneParameters(node.Parameters)
		copy.Result = cloneType(node.Result)
		copy.Body = cloneBlock(node.Body)
		return &copy
	case *ast.DecisionDecl:
		copy := *node
		copy.Parameters = cloneParameters(node.Parameters)
		copy.Rules = append([]ast.Rule(nil), node.Rules...)
		for index := range copy.Rules {
			copy.Rules[index].Condition = cloneExpression(node.Rules[index].Condition)
		}
		return &copy
	default:
		return nil
	}
}

func cloneParameters(parameters []ast.Parameter) []ast.Parameter {
	copy := append([]ast.Parameter(nil), parameters...)
	for index := range copy {
		copy[index].Type = cloneType(parameters[index].Type)
	}
	return copy
}

func cloneType(typ ast.Type) ast.Type {
	copy := typ
	if typ.Element != nil {
		element := cloneType(*typ.Element)
		copy.Element = &element
	}
	return copy
}

func cloneBlock(block *ast.Block) *ast.Block {
	if block == nil {
		return nil
	}
	copy := *block
	copy.Statements = make([]ast.Statement, len(block.Statements))
	for index, statement := range block.Statements {
		copy.Statements[index] = cloneStatement(statement)
	}
	return &copy
}

func cloneStatement(statement ast.Statement) ast.Statement {
	switch node := statement.(type) {
	case *ast.LetStmt:
		copy := *node
		if node.Annotation != nil {
			annotation := cloneType(*node.Annotation)
			copy.Annotation = &annotation
		}
		copy.Initializer = cloneExpression(node.Initializer)
		return &copy
	case *ast.ReturnStmt:
		copy := *node
		copy.Value = cloneExpression(node.Value)
		return &copy
	case *ast.IfStmt:
		copy := *node
		copy.Condition = cloneExpression(node.Condition)
		copy.Then = cloneBlock(node.Then)
		copy.Else = cloneBlock(node.Else)
		return &copy
	default:
		return nil
	}
}

func cloneExpression(expression ast.Expression) ast.Expression {
	switch node := expression.(type) {
	case *ast.LiteralExpr:
		copy := *node
		return &copy
	case *ast.IdentifierExpr:
		copy := *node
		return &copy
	case *ast.UnaryExpr:
		copy := *node
		copy.Operand = cloneExpression(node.Operand)
		return &copy
	case *ast.BinaryExpr:
		copy := *node
		copy.Left = cloneExpression(node.Left)
		copy.Right = cloneExpression(node.Right)
		return &copy
	case *ast.CallExpr:
		copy := *node
		copy.Arguments = make([]ast.Expression, len(node.Arguments))
		for index, argument := range node.Arguments {
			copy.Arguments[index] = cloneExpression(argument)
		}
		return &copy
	case *ast.EvidenceValueExpr:
		copy := *node
		copy.Receiver = cloneExpression(node.Receiver).(*ast.IdentifierExpr)
		return &copy
	case *ast.GroupExpr:
		copy := *node
		copy.Expression = cloneExpression(node.Expression)
		return &copy
	case *ast.UnknownPredicateExpr:
		copy := *node
		copy.Operand = cloneExpression(node.Operand)
		return &copy
	default:
		return nil
	}
}
