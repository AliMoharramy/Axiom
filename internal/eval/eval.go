// Package eval executes sealed, statically checked Axiom programs.
package eval

import (
	"math"
	"strings"
	"unicode/utf8"

	"github.com/AliMoharramy/Axiom/internal/ast"
	"github.com/AliMoharramy/Axiom/internal/checker"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/source"
	"github.com/AliMoharramy/Axiom/internal/token"
	"github.com/AliMoharramy/Axiom/internal/trace"
	"github.com/AliMoharramy/Axiom/internal/value"
)

type runtimeType struct {
	kind    value.Kind
	element value.Kind
}

type environment struct {
	parent *environment
	values map[string]value.Value
}

func newEnvironment(parent *environment) *environment {
	return &environment{parent: parent, values: make(map[string]value.Value)}
}

func (e *environment) define(name string, item value.Value) bool {
	if _, exists := e.values[name]; exists {
		return false
	}
	e.values[name] = item
	return true
}

func (e *environment) lookup(name string) (value.Value, bool) {
	for current := e; current != nil; current = current.parent {
		item, ok := current.values[name]
		if ok {
			return item, true
		}
	}
	return value.Value{}, false
}

type machine struct {
	functions map[string]*ast.FunctionDecl
	steps     int
	active    int
}

type returned struct {
	value value.Value
	ok    bool
}

// Evaluate applies one named decision to values already decoded against its
// checked signature. The input map is validated completely before any guard
// is evaluated. A failed evaluation never returns a partial result.
func Evaluate(program *checker.CheckedProgram, decisionName string, inputs map[string]value.Value) (*trace.Result, error) {
	if program == nil || !program.IsChecked() {
		return nil, invariantWithoutSpan("invalid checked program")
	}
	syntax := program.Program()
	if syntax == nil {
		return nil, invariantWithoutSpan("invalid checked program")
	}
	functions := make(map[string]*ast.FunctionDecl)
	var decision *ast.DecisionDecl
	for _, declaration := range syntax.Declarations {
		switch node := declaration.(type) {
		case *ast.FunctionDecl:
			if node == nil {
				return nil, invariantError("invalid checked declaration", syntax.Span)
			}
			functions[node.Name] = node
		case *ast.DecisionDecl:
			if node == nil {
				return nil, invariantError("invalid checked declaration", syntax.Span)
			}
			if node.Name == decisionName {
				decision = node
			}
		default:
			return nil, invariantError("invalid checked declaration", syntax.Span)
		}
	}
	if decision == nil {
		return nil, diagnostic.WithoutSpan(diagnostic.LookupError, "unknown decision")
	}
	if err := validateInputs(decision.Parameters, inputs); err != nil {
		return nil, err
	}
	state := &machine{functions: functions}
	env := newEnvironment(nil)
	for _, parameter := range decision.Parameters {
		if !env.define(parameter.Name, inputs[parameter.Name]) {
			return nil, invariantError("duplicate checked decision parameter", parameter.Span)
		}
	}
	result := &trace.Result{SpecVersion: "0.1", Decision: decision.Name, Trace: make([]trace.Event, 0, len(decision.Rules)+1)}
	for index, rule := range decision.Rules {
		if err := state.step(rule.Span); err != nil {
			return nil, err
		}
		condition, err := state.evalExpression(rule.Condition, env)
		if err != nil {
			return nil, err
		}
		matched, ok := condition.Bool()
		if !ok {
			return nil, invariantError("decision guard did not evaluate to Bool", rule.Condition.SourceSpan())
		}
		matchedCopy := matched
		if !matched {
			result.Trace = append(result.Trace, trace.Event{Rule: index + 1, Matched: &matchedCopy})
			continue
		}
		outcome, err := resultOutcome(rule.Outcome)
		if err != nil {
			return nil, err
		}
		result.Outcome = outcome
		result.Reason = rule.Outcome.Reason
		result.Trace = append(result.Trace, trace.Event{Rule: index + 1, Matched: &matchedCopy, Outcome: outcome, Reason: rule.Outcome.Reason})
		return result, nil
	}
	if err := state.step(decision.Fallback.Span); err != nil {
		return nil, err
	}
	outcome, err := resultOutcome(decision.Fallback)
	if err != nil {
		return nil, err
	}
	result.Outcome = outcome
	result.Reason = decision.Fallback.Reason
	result.Trace = append(result.Trace, trace.Event{Rule: len(decision.Rules) + 1, Outcome: outcome, Reason: decision.Fallback.Reason})
	return result, nil
}

func validateInputs(parameters []ast.Parameter, inputs map[string]value.Value) error {
	if len(inputs) != len(parameters) {
		return invariantWithoutSpan("host values do not match the checked decision signature")
	}
	for _, parameter := range parameters {
		item, ok := inputs[parameter.Name]
		if !ok {
			return invariantError("host values do not match the checked decision signature", parameter.Span)
		}
		typ, ok := typeFromAST(parameter.Type)
		if !ok || !validValue(item, typ) {
			return invariantError("host value does not match the checked decision signature", parameter.Span)
		}
	}
	return nil
}

func typeFromAST(typ ast.Type) (runtimeType, bool) {
	switch typ.Kind {
	case ast.IntType:
		return runtimeType{kind: value.IntKind}, typ.Element == nil
	case ast.BoolType:
		return runtimeType{kind: value.BoolKind}, typ.Element == nil
	case ast.TextType:
		return runtimeType{kind: value.TextKind}, typ.Element == nil
	case ast.UnitType:
		return runtimeType{kind: value.UnitKind}, typ.Element == nil
	case ast.EvidenceType:
		if typ.Element == nil {
			return runtimeType{}, false
		}
		element, ok := typeFromAST(*typ.Element)
		if !ok || (element.kind != value.IntKind && element.kind != value.BoolKind && element.kind != value.TextKind) {
			return runtimeType{}, false
		}
		return runtimeType{kind: value.EvidenceKind, element: element.kind}, true
	default:
		return runtimeType{}, false
	}
}

func validValue(item value.Value, typ runtimeType) bool {
	if item.Kind() != typ.kind {
		return false
	}
	switch typ.kind {
	case value.IntKind:
		_, ok := item.Int()
		return ok
	case value.BoolKind:
		_, ok := item.Bool()
		return ok
	case value.TextKind:
		text, ok := item.Text()
		return ok && utf8.ValidString(text) && len(text) <= source.MaxDecodedTextBytes
	case value.UnitKind:
		return true
	case value.EvidenceKind:
		evidence, ok := item.Evidence()
		if !ok || evidence.Element() != typ.element {
			return false
		}
		switch evidence.State() {
		case value.EvidenceKnown:
			payload, exists := evidence.KnownValue()
			sourceName, reference := evidence.Metadata()
			return exists && validValue(payload, runtimeType{kind: typ.element}) && validMetadata(sourceName) && validMetadata(reference)
		case value.EvidenceUnknown:
			reason := evidence.UnknownReason()
			return reason == "missing" || reason == "rejected" || reason == "unavailable"
		default:
			return false
		}
	default:
		return false
	}
}

func validMetadata(text string) bool {
	return utf8.ValidString(text) && strings.TrimSpace(text) != "" && len(text) <= source.MaxDecodedTextBytes
}

func (m *machine) step(span source.Span) error {
	if m.steps >= source.MaxEvaluationSteps {
		return diagnostic.At(diagnostic.EvaluationLimitError, "evaluation exceeds the 10000-step limit", span)
	}
	m.steps++
	return nil
}

func (m *machine) evalExpression(expression ast.Expression, env *environment) (value.Value, error) {
	if expression == nil {
		return value.Value{}, invariantWithoutSpan("missing checked expression")
	}
	if err := m.step(expression.SourceSpan()); err != nil {
		return value.Value{}, err
	}
	switch node := expression.(type) {
	case *ast.LiteralExpr:
		switch node.Kind {
		case ast.IntType:
			integer, ok := node.Value.(int64)
			if ok {
				return value.Int(integer), nil
			}
		case ast.BoolType:
			boolean, ok := node.Value.(bool)
			if ok {
				return value.Bool(boolean), nil
			}
		case ast.TextType:
			text, ok := node.Value.(string)
			if ok {
				item, err := value.Text(text)
				if err == nil {
					return item, nil
				}
			}
		}
		return value.Value{}, invariantError("invalid checked literal", node.Span)
	case *ast.IdentifierExpr:
		item, ok := env.lookup(node.Name)
		if !ok {
			return value.Value{}, invariantError("checked identifier is not bound", node.Span)
		}
		return item, nil
	case *ast.UnaryExpr:
		operand, err := m.evalExpression(node.Operand, env)
		if err != nil {
			return value.Value{}, err
		}
		switch node.Operator {
		case token.Bang:
			boolean, ok := operand.Bool()
			if ok {
				return value.Bool(!boolean), nil
			}
		case token.Minus:
			integer, ok := operand.Int()
			if ok {
				if integer == math.MinInt64 {
					return value.Value{}, arithmeticError("integer negation overflow", node.Span)
				}
				return value.Int(-integer), nil
			}
		}
		return value.Value{}, invariantError("invalid checked unary operation", node.Span)
	case *ast.BinaryExpr:
		return m.evalBinary(node, env)
	case *ast.CallExpr:
		return m.evalCall(node, env)
	case *ast.EvidenceValueExpr:
		item, ok := env.lookup(node.Receiver.Name)
		if !ok {
			return value.Value{}, invariantError("checked evidence identifier is not bound", node.Span)
		}
		evidence, ok := item.Evidence()
		if !ok || evidence.State() != value.EvidenceKnown {
			return value.Value{}, invariantError("evidence value access requires Known evidence", node.Span)
		}
		payload, ok := evidence.KnownValue()
		if !ok || payload.Kind() != evidence.Element() || !validValue(payload, runtimeType{kind: evidence.Element()}) {
			return value.Value{}, invariantError("invalid Known evidence payload", node.Span)
		}
		return payload, nil
	case *ast.GroupExpr:
		return m.evalExpression(node.Expression, env)
	case *ast.UnknownPredicateExpr:
		item, err := m.evalExpression(node.Operand, env)
		if err != nil {
			return value.Value{}, err
		}
		evidence, ok := item.Evidence()
		if !ok {
			return value.Value{}, invariantError("unknown predicate requires evidence", node.Span)
		}
		return value.Bool(evidence.State() == value.EvidenceUnknown), nil
	default:
		return value.Value{}, invariantError("unknown checked expression", expression.SourceSpan())
	}
}

func (m *machine) evalBinary(node *ast.BinaryExpr, env *environment) (value.Value, error) {
	left, err := m.evalExpression(node.Left, env)
	if err != nil {
		return value.Value{}, err
	}
	if node.Operator == token.And || node.Operator == token.Or {
		boolean, ok := left.Bool()
		if !ok {
			return value.Value{}, invariantError("invalid checked logical operand", node.Left.SourceSpan())
		}
		if node.Operator == token.And && !boolean {
			return value.Bool(false), nil
		}
		if node.Operator == token.Or && boolean {
			return value.Bool(true), nil
		}
	}
	right, err := m.evalExpression(node.Right, env)
	if err != nil {
		return value.Value{}, err
	}
	if node.Operator == token.And || node.Operator == token.Or {
		boolean, ok := right.Bool()
		if !ok {
			return value.Value{}, invariantError("invalid checked logical operand", node.Right.SourceSpan())
		}
		return value.Bool(boolean), nil
	}
	leftInt, leftIsInt := left.Int()
	rightInt, rightIsInt := right.Int()
	switch node.Operator {
	case token.Plus:
		if leftIsInt && rightIsInt {
			result := leftInt + rightInt
			if (rightInt > 0 && result < leftInt) || (rightInt < 0 && result > leftInt) {
				return value.Value{}, arithmeticError("integer addition overflow", node.Span)
			}
			return value.Int(result), nil
		}
	case token.Minus:
		if leftIsInt && rightIsInt {
			result := leftInt - rightInt
			if (rightInt < 0 && result < leftInt) || (rightInt > 0 && result > leftInt) {
				return value.Value{}, arithmeticError("integer subtraction overflow", node.Span)
			}
			return value.Int(result), nil
		}
	case token.Star:
		if leftIsInt && rightIsInt {
			if leftInt == math.MinInt64 && rightInt == -1 || rightInt == math.MinInt64 && leftInt == -1 {
				return value.Value{}, arithmeticError("integer multiplication overflow", node.Span)
			}
			result := leftInt * rightInt
			if rightInt != 0 && result/rightInt != leftInt {
				return value.Value{}, arithmeticError("integer multiplication overflow", node.Span)
			}
			return value.Int(result), nil
		}
	case token.Slash:
		if leftIsInt && rightIsInt {
			if rightInt == 0 {
				return value.Value{}, arithmeticError("division by zero", node.Span)
			}
			if leftInt == math.MinInt64 && rightInt == -1 {
				return value.Value{}, arithmeticError("integer division overflow", node.Span)
			}
			return value.Int(leftInt / rightInt), nil
		}
	case token.Less, token.LessEqual, token.Greater, token.GreaterEqual:
		if leftIsInt && rightIsInt {
			switch node.Operator {
			case token.Less:
				return value.Bool(leftInt < rightInt), nil
			case token.LessEqual:
				return value.Bool(leftInt <= rightInt), nil
			case token.Greater:
				return value.Bool(leftInt > rightInt), nil
			default:
				return value.Bool(leftInt >= rightInt), nil
			}
		}
	case token.Equal, token.NotEqual:
		result, ok := equalScalars(left, right)
		if ok {
			if node.Operator == token.NotEqual {
				result = !result
			}
			return value.Bool(result), nil
		}
	}
	return value.Value{}, invariantError("invalid checked binary operation", node.Span)
}

func equalScalars(left, right value.Value) (bool, bool) {
	if left.Kind() != right.Kind() {
		return false, false
	}
	switch left.Kind() {
	case value.IntKind:
		leftValue, _ := left.Int()
		rightValue, _ := right.Int()
		return leftValue == rightValue, true
	case value.BoolKind:
		leftValue, _ := left.Bool()
		rightValue, _ := right.Bool()
		return leftValue == rightValue, true
	case value.TextKind:
		leftValue, _ := left.Text()
		rightValue, _ := right.Text()
		return leftValue == rightValue, true
	default:
		return false, false
	}
}

func (m *machine) evalCall(node *ast.CallExpr, caller *environment) (value.Value, error) {
	function, ok := m.functions[node.Callee]
	if !ok || function == nil {
		return value.Value{}, invariantError("checked function is not present", node.NameSpan)
	}
	if len(node.Arguments) != len(function.Parameters) {
		return value.Value{}, invariantError("checked function argument count changed", node.Span)
	}
	arguments := make([]value.Value, len(node.Arguments))
	for index, expression := range node.Arguments {
		argument, err := m.evalExpression(expression, caller)
		if err != nil {
			return value.Value{}, err
		}
		typ, valid := typeFromAST(function.Parameters[index].Type)
		if !valid || !validValue(argument, typ) {
			return value.Value{}, invariantError("checked function argument type changed", expression.SourceSpan())
		}
		arguments[index] = argument
	}
	if m.active >= source.MaxActiveCalls {
		return value.Value{}, diagnostic.At(diagnostic.EvaluationLimitError, "evaluation exceeds the 32-active-call limit", node.Span)
	}
	if err := m.step(node.Span); err != nil {
		return value.Value{}, err
	}
	m.active++
	defer func() { m.active-- }()
	callee := newEnvironment(nil)
	for index, parameter := range function.Parameters {
		if !callee.define(parameter.Name, arguments[index]) {
			return value.Value{}, invariantError("duplicate checked function parameter", parameter.Span)
		}
	}
	returnedValue, err := m.executeBlock(function.Body, callee)
	if err != nil {
		return value.Value{}, err
	}
	if !returnedValue.ok {
		return value.Value{}, invariantError("checked function fell through", function.Body.Span)
	}
	expected, ok := typeFromAST(function.Result)
	if !ok || !validValue(returnedValue.value, expected) {
		return value.Value{}, invariantError("checked function returned an invalid value", function.Body.Span)
	}
	return returnedValue.value, nil
}

func (m *machine) executeBlock(block *ast.Block, env *environment) (returned, error) {
	if block == nil {
		return returned{}, invariantError("missing checked block", source.Span{})
	}
	for _, statement := range block.Statements {
		if statement == nil {
			return returned{}, invariantError("missing checked statement", block.Span)
		}
		if err := m.step(statement.SourceSpan()); err != nil {
			return returned{}, err
		}
		switch node := statement.(type) {
		case *ast.LetStmt:
			item, err := m.evalExpression(node.Initializer, env)
			if err != nil {
				return returned{}, err
			}
			if node.Annotation != nil {
				typ, ok := typeFromAST(*node.Annotation)
				if !ok || !validValue(item, typ) {
					return returned{}, invariantError("checked binding type changed", node.Span)
				}
			}
			if !env.define(node.Name, item) {
				return returned{}, invariantError("duplicate checked binding", node.NameSpan)
			}
		case *ast.ReturnStmt:
			if node.Value == nil {
				return returned{value: value.Unit(), ok: true}, nil
			}
			item, err := m.evalExpression(node.Value, env)
			if err != nil {
				return returned{}, err
			}
			return returned{value: item, ok: true}, nil
		case *ast.IfStmt:
			condition, err := m.evalExpression(node.Condition, env)
			if err != nil {
				return returned{}, err
			}
			selected, ok := condition.Bool()
			if !ok {
				return returned{}, invariantError("checked if condition did not evaluate to Bool", node.Condition.SourceSpan())
			}
			branch := node.Else
			if selected {
				branch = node.Then
			}
			if branch != nil {
				child := newEnvironment(env)
				flow, err := m.executeBlock(branch, child)
				if err != nil || flow.ok {
					return flow, err
				}
			}
		default:
			return returned{}, invariantError("unknown checked statement", statement.SourceSpan())
		}
	}
	return returned{}, nil
}

func resultOutcome(outcome ast.Outcome) (trace.Outcome, error) {
	switch outcome.Kind {
	case ast.AllowOutcome:
		return trace.Allow, nil
	case ast.DenyOutcome:
		return trace.Deny, nil
	case ast.ReviewOutcome:
		return trace.Review, nil
	default:
		return "", invariantError("invalid checked decision outcome", outcome.Span)
	}
}

func arithmeticError(message string, span source.Span) error {
	return diagnostic.At(diagnostic.ArithmeticError, message, span)
}

func invariantError(message string, span source.Span) error {
	return diagnostic.At(diagnostic.RuntimeInvariantError, message, span)
}

func invariantWithoutSpan(message string) error {
	return diagnostic.WithoutSpan(diagnostic.RuntimeInvariantError, message)
}
