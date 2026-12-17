package checker

import (
	"strings"

	"github.com/AliMoharramy/Axiom/internal/ast"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/source"
	"github.com/AliMoharramy/Axiom/internal/token"
)

type binding struct {
	typ valueType
}

type scope struct {
	parent   *scope
	bindings map[string]*binding
}

func newScope(parent *scope) *scope {
	return &scope{parent: parent, bindings: make(map[string]*binding)}
}

func (s *scope) define(name string, value *binding) bool {
	if _, exists := s.bindings[name]; exists {
		return false
	}
	s.bindings[name] = value
	return true
}

func (s *scope) resolve(name string) (*binding, bool) {
	for current := s; current != nil; current = current.parent {
		if value, exists := current.bindings[name]; exists {
			return value, true
		}
	}
	return nil, false
}

type knownFacts map[*binding]struct{}

func copyFacts(facts knownFacts) knownFacts {
	copy := make(knownFacts, len(facts)+1)
	for value := range facts {
		copy[value] = struct{}{}
	}
	return copy
}

func (c *checker) parameterScope(parameters []ast.Parameter) *scope {
	result := newScope(nil)
	for _, parameter := range parameters {
		typ, _ := typeFromAST(parameter.Type)
		result.define(parameter.Name, &binding{typ: typ})
	}
	return result
}

func (c *checker) checkFunction(function *ast.FunctionDecl) error {
	info := c.globals[function.Name]
	scope := c.parameterScope(function.Parameters)
	previous := c.currentFunction
	c.currentFunction = function.Name
	defer func() { c.currentFunction = previous }()
	terminates, err := c.checkBlock(function.Body, scope, info.result, make(knownFacts), false)
	if err != nil {
		return err
	}
	if !terminates {
		return diagnostic.At(diagnostic.FlowError, "function does not return on every path", function.Body.Span)
	}
	return nil
}

func (c *checker) checkDecision(decision *ast.DecisionDecl) error {
	scope := c.parameterScope(decision.Parameters)
	facts := make(knownFacts)
	for _, rule := range decision.Rules {
		conditionType, err := c.checkExpression(rule.Condition, scope, facts)
		if err != nil {
			return err
		}
		if conditionType.kind != ast.BoolType {
			return diagnostic.At(diagnostic.TypeError, "decision guard must have type Bool", rule.Condition.SourceSpan())
		}
		if err := checkOutcome(rule.Outcome); err != nil {
			return err
		}
		if value, ok := exactUnknownBinding(rule.Condition, scope); ok {
			facts[value] = struct{}{}
		}
	}
	return checkOutcome(decision.Fallback)
}

func checkOutcome(outcome ast.Outcome) error {
	switch outcome.Kind {
	case ast.AllowOutcome, ast.DenyOutcome, ast.ReviewOutcome:
	default:
		return diagnostic.At(diagnostic.TypeError, "invalid decision outcome", outcome.Span)
	}
	if strings.TrimSpace(outcome.Reason) == "" {
		return diagnostic.At(diagnostic.ReasonError, "decision reason must not be empty", outcome.Span)
	}
	if len(outcome.Reason) > source.MaxDecodedTextBytes {
		return diagnostic.At(diagnostic.LimitError, "decision reason exceeds the 4096-byte text limit", outcome.Span)
	}
	return nil
}

func (c *checker) checkBlock(block *ast.Block, parent *scope, result valueType, facts knownFacts, childScope bool) (bool, error) {
	current := parent
	if childScope {
		current = newScope(parent)
	}
	for index, statement := range block.Statements {
		terminates, err := c.checkStatement(statement, current, result, facts)
		if err != nil {
			return false, err
		}
		if terminates {
			if index+1 < len(block.Statements) {
				return false, diagnostic.At(diagnostic.FlowError, "unreachable statement", block.Statements[index+1].SourceSpan())
			}
			return true, nil
		}
	}
	return false, nil
}

func (c *checker) checkStatement(statement ast.Statement, scope *scope, result valueType, facts knownFacts) (bool, error) {
	switch node := statement.(type) {
	case *ast.LetStmt:
		initializerType, err := c.checkExpression(node.Initializer, scope, facts)
		if err != nil {
			return false, err
		}
		bindingType := initializerType
		if node.Annotation != nil {
			annotated, ok := typeFromAST(*node.Annotation)
			if !ok {
				return false, diagnostic.At(diagnostic.TypeError, "invalid binding annotation", node.Annotation.Span)
			}
			if !annotated.equal(initializerType) {
				return false, diagnostic.At(diagnostic.TypeError, "binding annotation does not match initializer type", node.Annotation.Span)
			}
			bindingType = annotated
		}
		if !scope.define(node.Name, &binding{typ: bindingType}) {
			return false, diagnostic.At(diagnostic.NameError, "duplicate binding in the same scope", node.NameSpan)
		}
		return false, nil
	case *ast.ReturnStmt:
		if node.Value == nil {
			if result.kind != ast.UnitType {
				return false, diagnostic.At(diagnostic.TypeError, "bare return is valid only for Unit functions", node.Span)
			}
			return true, nil
		}
		valueType, err := c.checkExpression(node.Value, scope, facts)
		if err != nil {
			return false, err
		}
		if !valueType.equal(result) {
			return false, diagnostic.At(diagnostic.TypeError, "return value does not match function result type", node.Value.SourceSpan())
		}
		return true, nil
	case *ast.IfStmt:
		conditionType, err := c.checkExpression(node.Condition, scope, facts)
		if err != nil {
			return false, err
		}
		if conditionType.kind != ast.BoolType {
			return false, diagnostic.At(diagnostic.TypeError, "if guard must have type Bool", node.Condition.SourceSpan())
		}
		thenFacts := copyFacts(facts)
		elseFacts := copyFacts(facts)
		if value, ok := exactUnknownBinding(node.Condition, scope); ok {
			elseFacts[value] = struct{}{}
		}
		thenTerminates, err := c.checkBlock(node.Then, scope, result, thenFacts, true)
		if err != nil {
			return false, err
		}
		if node.Else == nil {
			return false, nil
		}
		elseTerminates, err := c.checkBlock(node.Else, scope, result, elseFacts, true)
		if err != nil {
			return false, err
		}
		return thenTerminates && elseTerminates, nil
	default:
		return false, diagnostic.At(diagnostic.TypeError, "invalid statement", statement.SourceSpan())
	}
}

func (c *checker) checkExpression(expression ast.Expression, scope *scope, facts knownFacts) (valueType, error) {
	switch node := expression.(type) {
	case *ast.LiteralExpr:
		return literalType(node)
	case *ast.IdentifierExpr:
		value, ok := scope.resolve(node.Name)
		if !ok {
			return valueType{}, diagnostic.At(diagnostic.NameError, "undefined identifier", node.Span)
		}
		return value.typ, nil
	case *ast.UnaryExpr:
		operand, err := c.checkExpression(node.Operand, scope, facts)
		if err != nil {
			return valueType{}, err
		}
		switch node.Operator {
		case token.Minus:
			if operand.kind == ast.IntType {
				return valueType{kind: ast.IntType}, nil
			}
		case token.Bang:
			if operand.kind == ast.BoolType {
				return valueType{kind: ast.BoolType}, nil
			}
		}
		return valueType{}, diagnostic.At(diagnostic.TypeError, "invalid unary operation", node.Span)
	case *ast.BinaryExpr:
		left, err := c.checkExpression(node.Left, scope, facts)
		if err != nil {
			return valueType{}, err
		}
		right, err := c.checkExpression(node.Right, scope, facts)
		if err != nil {
			return valueType{}, err
		}
		return binaryType(node.Operator, left, right, node.Span)
	case *ast.CallExpr:
		info, ok := c.globals[node.Callee]
		if !ok {
			return valueType{}, diagnostic.At(diagnostic.NameError, "unknown function", node.NameSpan)
		}
		if info.kind != functionDeclaration {
			return valueType{}, diagnostic.At(diagnostic.NameError, "decisions cannot be called as functions", node.NameSpan)
		}
		if c.currentFunction != "" {
			c.callEdges[c.currentFunction] = append(c.callEdges[c.currentFunction], callEdge{target: node.Callee, span: node.NameSpan})
		}
		arguments := make([]valueType, 0, len(node.Arguments))
		for _, argument := range node.Arguments {
			typ, err := c.checkExpression(argument, scope, facts)
			if err != nil {
				return valueType{}, err
			}
			arguments = append(arguments, typ)
		}
		if len(arguments) != len(info.parameters) {
			return valueType{}, diagnostic.At(diagnostic.TypeError, "incorrect function argument count", node.Span)
		}
		for index, argumentType := range arguments {
			if !argumentType.equal(info.parameters[index]) {
				return valueType{}, diagnostic.At(diagnostic.TypeError, "function argument type mismatch", node.Arguments[index].SourceSpan())
			}
		}
		return info.result, nil
	case *ast.EvidenceValueExpr:
		value, ok := scope.resolve(node.Receiver.Name)
		if !ok {
			return valueType{}, diagnostic.At(diagnostic.NameError, "undefined evidence identifier", node.Receiver.Span)
		}
		if value.typ.kind != ast.EvidenceType {
			return valueType{}, diagnostic.At(diagnostic.TypeError, "value access requires Evidence", node.Span)
		}
		if _, ok := facts[value]; !ok {
			return valueType{}, diagnostic.At(diagnostic.EvidenceError, "evidence value is not known on this path", node.Span)
		}
		return valueType{kind: value.typ.element}, nil
	case *ast.GroupExpr:
		return c.checkExpression(node.Expression, scope, facts)
	case *ast.UnknownPredicateExpr:
		operand, err := c.checkExpression(node.Operand, scope, facts)
		if err != nil {
			return valueType{}, err
		}
		if operand.kind != ast.EvidenceType {
			return valueType{}, diagnostic.At(diagnostic.TypeError, "is unknown requires Evidence", node.Operand.SourceSpan())
		}
		return valueType{kind: ast.BoolType}, nil
	default:
		return valueType{}, diagnostic.At(diagnostic.TypeError, "invalid expression", expression.SourceSpan())
	}
}

func literalType(node *ast.LiteralExpr) (valueType, error) {
	switch node.Kind {
	case ast.IntType:
		if _, ok := node.Value.(int64); ok {
			return valueType{kind: ast.IntType}, nil
		}
	case ast.BoolType:
		if _, ok := node.Value.(bool); ok {
			return valueType{kind: ast.BoolType}, nil
		}
	case ast.TextType:
		if text, ok := node.Value.(string); ok {
			if len(text) > source.MaxDecodedTextBytes {
				return valueType{}, diagnostic.At(diagnostic.LimitError, "text literal exceeds the 4096-byte limit", node.Span)
			}
			return valueType{kind: ast.TextType}, nil
		}
	}
	return valueType{}, diagnostic.At(diagnostic.TypeError, "invalid literal", node.Span)
}

func binaryType(operator token.Kind, left, right valueType, span source.Span) (valueType, error) {
	result := valueType{}
	valid := false
	switch operator {
	case token.Plus, token.Minus, token.Star, token.Slash:
		valid = left.kind == ast.IntType && right.kind == ast.IntType
		result.kind = ast.IntType
	case token.Less, token.LessEqual, token.Greater, token.GreaterEqual:
		valid = left.kind == ast.IntType && right.kind == ast.IntType
		result.kind = ast.BoolType
	case token.Equal, token.NotEqual:
		valid = left.equal(right) && scalarType(left.kind)
		result.kind = ast.BoolType
	case token.And, token.Or:
		valid = left.kind == ast.BoolType && right.kind == ast.BoolType
		result.kind = ast.BoolType
	}
	if !valid {
		return valueType{}, diagnostic.At(diagnostic.TypeError, "invalid binary operation", span)
	}
	return result, nil
}

func exactUnknownBinding(expression ast.Expression, scope *scope) (*binding, bool) {
	for {
		group, ok := expression.(*ast.GroupExpr)
		if !ok {
			break
		}
		expression = group.Expression
	}
	predicate, ok := expression.(*ast.UnknownPredicateExpr)
	if !ok {
		return nil, false
	}
	identifier, ok := predicate.Operand.(*ast.IdentifierExpr)
	if !ok {
		return nil, false
	}
	value, ok := scope.resolve(identifier.Name)
	if !ok || value.typ.kind != ast.EvidenceType {
		return nil, false
	}
	return value, true
}
