package parser

import (
	"github.com/AliMoharramy/Axiom/internal/ast"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/lexer"
	"github.com/AliMoharramy/Axiom/internal/source"
	"github.com/AliMoharramy/Axiom/internal/token"
)

func Parse(file *source.File) (*ast.Program, error) {
	tokens, err := lexer.Lex(file)
	if err != nil {
		return nil, err
	}
	return ParseTokens(file, tokens)
}

func ParseTokens(file *source.File, tokens []token.Token) (*ast.Program, error) {
	if len(tokens) == 0 || tokens[len(tokens)-1].Kind != token.EOF {
		eof := file.Span(file.Len(), file.Len())
		tokens = append(append([]token.Token(nil), tokens...), token.Token{Kind: token.EOF, Span: eof})
	}
	p := &parser{file: file, tokens: tokens}
	return p.parseProgram()
}

type parser struct {
	file    *source.File
	tokens  []token.Token
	current int
	depth   int
}

func (p *parser) parseProgram() (*ast.Program, error) {
	declarations := make([]ast.Declaration, 0)
	for !p.check(token.EOF) {
		if len(declarations) >= source.MaxDeclarations {
			return nil, p.limit("program exceeds the 128-declaration limit", p.peek().Span)
		}
		declaration, err := p.parseDeclaration()
		if err != nil {
			return nil, err
		}
		declarations = append(declarations, declaration)
	}
	if len(declarations) == 0 {
		return nil, p.syntax("expected a function or decision declaration", p.peek().Span)
	}
	return &ast.Program{Declarations: declarations, Span: p.file.Span(0, p.file.Len())}, nil
}

func (p *parser) parseDeclaration() (ast.Declaration, error) {
	switch p.peek().Kind {
	case token.KeywordFn:
		return p.parseFunction()
	case token.KeywordDecision:
		return p.parseDecision()
	default:
		return nil, p.syntax("expected a function or decision declaration", p.peek().Span)
	}
}

func (p *parser) parseFunction() (ast.Declaration, error) {
	start := p.advance()
	name, err := p.expect(token.Identifier, "expected function name")
	if err != nil {
		return nil, err
	}
	if _, err = p.expect(token.LeftParen, "expected '(' after function name"); err != nil {
		return nil, err
	}
	parameters, err := p.parseParameters()
	if err != nil {
		return nil, err
	}
	if _, err = p.expect(token.RightParen, "expected ')' after parameters"); err != nil {
		return nil, err
	}
	if _, err = p.expect(token.Arrow, "expected '->' before return type"); err != nil {
		return nil, err
	}
	result, err := p.parseType()
	if err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &ast.FunctionDecl{
		Name:       name.Lexeme,
		NameSpan:   name.Span,
		Parameters: parameters,
		Result:     result,
		Body:       body,
		Span:       p.file.Span(start.Span.Start, body.Span.End),
	}, nil
}

func (p *parser) parseDecision() (ast.Declaration, error) {
	start := p.advance()
	name, err := p.expect(token.Identifier, "expected decision name")
	if err != nil {
		return nil, err
	}
	if _, err = p.expect(token.LeftParen, "expected '(' after decision name"); err != nil {
		return nil, err
	}
	parameters, err := p.parseParameters()
	if err != nil {
		return nil, err
	}
	if _, err = p.expect(token.RightParen, "expected ')' after parameters"); err != nil {
		return nil, err
	}
	open, err := p.expect(token.LeftBrace, "expected '{' before decision rules")
	if err != nil {
		return nil, err
	}
	if err := p.enter(open.Span); err != nil {
		return nil, err
	}
	defer p.leave()

	rules := make([]ast.Rule, 0)
	for p.check(token.KeywordWhen) {
		ruleStart := p.advance()
		condition, parseErr := p.parseExpression()
		if parseErr != nil {
			return nil, parseErr
		}
		outcome, parseErr := p.parseOutcome()
		if parseErr != nil {
			return nil, parseErr
		}
		rules = append(rules, ast.Rule{
			Condition: condition,
			Outcome:   outcome,
			Span:      p.file.Span(ruleStart.Span.Start, outcome.Span.End),
		})
	}
	if !p.check(token.KeywordOtherwise) {
		return nil, p.syntax("decision requires an otherwise fallback", p.peek().Span)
	}
	fallback, err := p.parseOutcome()
	if err != nil {
		return nil, err
	}
	close, err := p.expect(token.RightBrace, "expected '}' after decision fallback")
	if err != nil {
		return nil, err
	}
	return &ast.DecisionDecl{
		Name:       name.Lexeme,
		NameSpan:   name.Span,
		Parameters: parameters,
		Rules:      rules,
		Fallback:   fallback,
		Span:       p.file.Span(start.Span.Start, close.Span.End),
	}, nil
}

func (p *parser) parseParameters() ([]ast.Parameter, error) {
	parameters := make([]ast.Parameter, 0)
	if p.check(token.RightParen) {
		return parameters, nil
	}
	for {
		if len(parameters) >= source.MaxParameters {
			return nil, p.limit("declaration exceeds the 32-parameter limit", p.peek().Span)
		}
		name, err := p.expect(token.Identifier, "expected parameter name")
		if err != nil {
			return nil, err
		}
		if _, err = p.expect(token.Colon, "expected ':' after parameter name"); err != nil {
			return nil, err
		}
		parameterType, err := p.parseType()
		if err != nil {
			return nil, err
		}
		parameters = append(parameters, ast.Parameter{
			Name: name.Lexeme,
			Type: parameterType,
			Span: p.file.Span(name.Span.Start, parameterType.Span.End),
		})
		if !p.match(token.Comma) {
			return parameters, nil
		}
	}
}

func (p *parser) parseType() (ast.Type, error) {
	start := p.peek()
	switch p.peek().Kind {
	case token.KeywordInt:
		p.advance()
		return ast.Type{Kind: ast.IntType, Span: start.Span}, nil
	case token.KeywordBool:
		p.advance()
		return ast.Type{Kind: ast.BoolType, Span: start.Span}, nil
	case token.KeywordText:
		p.advance()
		return ast.Type{Kind: ast.TextType, Span: start.Span}, nil
	case token.KeywordUnit:
		p.advance()
		return ast.Type{Kind: ast.UnitType, Span: start.Span}, nil
	case token.KeywordEvidence:
		p.advance()
		if _, err := p.expect(token.Less, "expected '<' after Evidence"); err != nil {
			return ast.Type{}, err
		}
		elementToken := p.peek()
		var elementKind ast.TypeKind
		switch elementToken.Kind {
		case token.KeywordInt:
			elementKind = ast.IntType
		case token.KeywordBool:
			elementKind = ast.BoolType
		case token.KeywordText:
			elementKind = ast.TextType
		default:
			return ast.Type{}, p.syntax("Evidence requires a scalar type", elementToken.Span)
		}
		p.advance()
		close, err := p.expect(token.Greater, "expected '>' after Evidence scalar type")
		if err != nil {
			return ast.Type{}, err
		}
		element := ast.Type{Kind: elementKind, Span: elementToken.Span}
		return ast.Type{
			Kind:    ast.EvidenceType,
			Element: &element,
			Span:    p.file.Span(start.Span.Start, close.Span.End),
		}, nil
	default:
		return ast.Type{}, p.syntax("expected a type", p.peek().Span)
	}
}

func (p *parser) parseBlock() (*ast.Block, error) {
	open, err := p.expect(token.LeftBrace, "expected '{' to begin block")
	if err != nil {
		return nil, err
	}
	if err := p.enter(open.Span); err != nil {
		return nil, err
	}
	defer p.leave()

	statements := make([]ast.Statement, 0)
	for !p.check(token.RightBrace) && !p.check(token.EOF) {
		statement, parseErr := p.parseStatement()
		if parseErr != nil {
			return nil, parseErr
		}
		statements = append(statements, statement)
	}
	close, err := p.expect(token.RightBrace, "expected '}' to close block")
	if err != nil {
		return nil, err
	}
	return &ast.Block{Statements: statements, Span: p.file.Span(open.Span.Start, close.Span.End)}, nil
}

func (p *parser) parseStatement() (ast.Statement, error) {
	switch p.peek().Kind {
	case token.KeywordLet:
		return p.parseLet()
	case token.KeywordReturn:
		return p.parseReturn()
	case token.KeywordIf:
		return p.parseIf()
	default:
		return nil, p.syntax("expected let, return, or if statement", p.peek().Span)
	}
}

func (p *parser) parseLet() (ast.Statement, error) {
	start := p.advance()
	name, err := p.expect(token.Identifier, "expected binding name")
	if err != nil {
		return nil, err
	}
	var annotation *ast.Type
	if p.match(token.Colon) {
		parsed, parseErr := p.parseType()
		if parseErr != nil {
			return nil, parseErr
		}
		annotation = &parsed
	}
	if _, err = p.expect(token.Assign, "expected '=' in let statement"); err != nil {
		return nil, err
	}
	initializer, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	end, err := p.expect(token.Semicolon, "expected ';' after let statement")
	if err != nil {
		return nil, err
	}
	return &ast.LetStmt{
		Name:        name.Lexeme,
		NameSpan:    name.Span,
		Annotation:  annotation,
		Initializer: initializer,
		Span:        p.file.Span(start.Span.Start, end.Span.End),
	}, nil
}

func (p *parser) parseReturn() (ast.Statement, error) {
	start := p.advance()
	var value ast.Expression
	if !p.check(token.Semicolon) {
		parsed, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		value = parsed
	}
	end, err := p.expect(token.Semicolon, "expected ';' after return statement")
	if err != nil {
		return nil, err
	}
	return &ast.ReturnStmt{Value: value, Span: p.file.Span(start.Span.Start, end.Span.End)}, nil
}

func (p *parser) parseIf() (ast.Statement, error) {
	start := p.advance()
	condition, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	thenBlock, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	var elseBlock *ast.Block
	if p.match(token.KeywordElse) {
		elseBlock, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
	}
	end := thenBlock.Span.End
	if elseBlock != nil {
		end = elseBlock.Span.End
	}
	return &ast.IfStmt{
		Condition: condition,
		Then:      thenBlock,
		Else:      elseBlock,
		Span:      p.file.Span(start.Span.Start, end),
	}, nil
}

func (p *parser) parseOutcome() (ast.Outcome, error) {
	start := p.peek()
	if start.Kind != token.KeywordOtherwise && start.Kind != token.LeftBrace {
		return ast.Outcome{}, p.syntax("expected decision outcome block", p.peek().Span)
	}
	if start.Kind == token.KeywordOtherwise {
		p.advance()
	}
	open, err := p.expect(token.LeftBrace, "expected '{' before decision outcome")
	if err != nil {
		return ast.Outcome{}, err
	}
	if err := p.enter(open.Span); err != nil {
		return ast.Outcome{}, err
	}
	defer p.leave()

	kindToken := p.peek()
	var kind ast.OutcomeKind
	switch kindToken.Kind {
	case token.KeywordAllow:
		kind = ast.AllowOutcome
	case token.KeywordDeny:
		kind = ast.DenyOutcome
	case token.KeywordReview:
		kind = ast.ReviewOutcome
	default:
		return ast.Outcome{}, p.syntax("expected allow, deny, or review outcome", kindToken.Span)
	}
	p.advance()
	if _, err = p.expect(token.KeywordBecause, "expected 'because' after outcome"); err != nil {
		return ast.Outcome{}, err
	}
	reason, err := p.expect(token.String, "expected text reason after 'because'")
	if err != nil {
		return ast.Outcome{}, err
	}
	if _, err = p.expect(token.Semicolon, "expected ';' after decision outcome"); err != nil {
		return ast.Outcome{}, err
	}
	close, err := p.expect(token.RightBrace, "expected '}' after decision outcome")
	if err != nil {
		return ast.Outcome{}, err
	}
	reasonText, _ := reason.Literal.(string)
	return ast.Outcome{
		Kind:   kind,
		Reason: reasonText,
		Span:   p.file.Span(start.Span.Start, close.Span.End),
	}, nil
}

func (p *parser) parseExpression() (ast.Expression, error) {
	return p.parseDisjunction()
}

func (p *parser) parseDisjunction() (ast.Expression, error) {
	left, err := p.parseConjunction()
	if err != nil {
		return nil, err
	}
	for p.match(token.Or) {
		operator := p.previous()
		right, parseErr := p.parseConjunction()
		if parseErr != nil {
			return nil, parseErr
		}
		left, parseErr = p.binary(operator, left, right)
		if parseErr != nil {
			return nil, parseErr
		}
	}
	return left, nil
}

func (p *parser) parseConjunction() (ast.Expression, error) {
	left, err := p.parseEquality()
	if err != nil {
		return nil, err
	}
	for p.match(token.And) {
		operator := p.previous()
		right, parseErr := p.parseEquality()
		if parseErr != nil {
			return nil, parseErr
		}
		left, parseErr = p.binary(operator, left, right)
		if parseErr != nil {
			return nil, parseErr
		}
	}
	return left, nil
}

func (p *parser) parseEquality() (ast.Expression, error) {
	left, err := p.parseComparison()
	if err != nil {
		return nil, err
	}
	if p.match(token.Equal, token.NotEqual) {
		operator := p.previous()
		right, parseErr := p.parseComparison()
		if parseErr != nil {
			return nil, parseErr
		}
		left, parseErr = p.binary(operator, left, right)
		if parseErr != nil {
			return nil, parseErr
		}
		if p.check(token.Equal) || p.check(token.NotEqual) {
			return nil, p.syntax("equality operators cannot be chained", p.peek().Span)
		}
	}
	return left, nil
}

func (p *parser) parseComparison() (ast.Expression, error) {
	left, err := p.parseSum()
	if err != nil {
		return nil, err
	}
	if p.match(token.Less, token.LessEqual, token.Greater, token.GreaterEqual) {
		operator := p.previous()
		right, parseErr := p.parseSum()
		if parseErr != nil {
			return nil, parseErr
		}
		left, parseErr = p.binary(operator, left, right)
		if parseErr != nil {
			return nil, parseErr
		}
		if isComparisonOperator(p.peek().Kind) {
			return nil, p.syntax("comparison operators cannot be chained", p.peek().Span)
		}
		return left, nil
	}
	if p.match(token.KeywordIs) {
		unknown, parseErr := p.expect(token.KeywordUnknown, "expected 'unknown' after 'is'")
		if parseErr != nil {
			return nil, parseErr
		}
		left, parseErr = p.unknownPredicate(left, left.SourceSpan().Start, unknown.Span.End)
		if parseErr != nil {
			return nil, parseErr
		}
		if isComparisonOperator(p.peek().Kind) {
			return nil, p.syntax("comparison operators cannot be chained", p.peek().Span)
		}
	}
	return left, nil
}

func (p *parser) parseSum() (ast.Expression, error) {
	left, err := p.parseProduct()
	if err != nil {
		return nil, err
	}
	for p.match(token.Plus, token.Minus) {
		operator := p.previous()
		right, parseErr := p.parseProduct()
		if parseErr != nil {
			return nil, parseErr
		}
		left, parseErr = p.binary(operator, left, right)
		if parseErr != nil {
			return nil, parseErr
		}
	}
	return left, nil
}

func (p *parser) parseProduct() (ast.Expression, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for p.match(token.Star, token.Slash) {
		operator := p.previous()
		right, parseErr := p.parseUnary()
		if parseErr != nil {
			return nil, parseErr
		}
		left, parseErr = p.binary(operator, left, right)
		if parseErr != nil {
			return nil, parseErr
		}
	}
	return left, nil
}

func (p *parser) parseUnary() (ast.Expression, error) {
	if p.match(token.Bang, token.Minus) {
		operator := p.previous()
		if err := p.enter(operator.Span); err != nil {
			return nil, err
		}
		defer p.leave()
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		expression := &ast.UnaryExpr{
			Operator: operator.Kind,
			Operand:  operand,
			Span:     p.file.Span(operator.Span.Start, operand.SourceSpan().End),
		}
		if expressionDepth(expression) > source.MaxNestingDepth {
			return nil, p.limit("expression exceeds the 64-node nesting limit", expression.Span)
		}
		return expression, nil
	}
	return p.parsePrimary()
}

func (p *parser) parsePrimary() (ast.Expression, error) {
	current := p.peek()
	switch current.Kind {
	case token.Integer:
		p.advance()
		return &ast.LiteralExpr{Value: current.Literal, Kind: ast.IntType, Span: current.Span}, nil
	case token.String:
		p.advance()
		value, _ := current.Literal.(string)
		return &ast.LiteralExpr{Value: value, Kind: ast.TextType, Span: current.Span}, nil
	case token.KeywordTrue, token.KeywordFalse:
		p.advance()
		value := current.Kind == token.KeywordTrue
		return &ast.LiteralExpr{Value: value, Kind: ast.BoolType, Span: current.Span}, nil
	case token.Identifier:
		p.advance()
		identifier := &ast.IdentifierExpr{Name: current.Lexeme, Span: current.Span}
		if p.check(token.LeftParen) {
			return p.parseCall(identifier)
		}
		if p.match(token.Dot) {
			if err := p.enter(current.Span); err != nil {
				return nil, err
			}
			defer p.leave()
			valueToken, err := p.expect(token.KeywordValue, "expected reserved word 'value' after '.'")
			if err != nil {
				return nil, err
			}
			return &ast.EvidenceValueExpr{
				Receiver: identifier,
				Span:     p.file.Span(current.Span.Start, valueToken.Span.End),
			}, nil
		}
		return identifier, nil
	case token.LeftParen:
		open := p.advance()
		if err := p.enter(open.Span); err != nil {
			return nil, err
		}
		defer p.leave()
		expression, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		close, err := p.expect(token.RightParen, "expected ')' after expression")
		if err != nil {
			return nil, err
		}
		group := &ast.GroupExpr{
			Expression: expression,
			Span:       p.file.Span(open.Span.Start, close.Span.End),
		}
		if expressionDepth(group) > source.MaxNestingDepth {
			return nil, p.limit("expression exceeds the 64-node nesting limit", group.Span)
		}
		return group, nil
	default:
		return nil, p.syntax("expected expression", current.Span)
	}
}

func (p *parser) parseCall(callee *ast.IdentifierExpr) (ast.Expression, error) {
	open := p.advance()
	if err := p.enter(open.Span); err != nil {
		return nil, err
	}
	defer p.leave()

	arguments := make([]ast.Expression, 0)
	if !p.check(token.RightParen) {
		for {
			argument, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			arguments = append(arguments, argument)
			if !p.match(token.Comma) {
				break
			}
		}
	}
	close, err := p.expect(token.RightParen, "expected ')' after arguments")
	if err != nil {
		return nil, err
	}
	call := &ast.CallExpr{
		Callee:    callee.Name,
		NameSpan:  callee.Span,
		Arguments: arguments,
		Span:      p.file.Span(callee.Span.Start, close.Span.End),
	}
	if expressionDepth(call) > source.MaxNestingDepth {
		return nil, p.limit("expression exceeds the 64-node nesting limit", call.Span)
	}
	return call, nil
}

func (p *parser) binary(operator token.Token, left, right ast.Expression) (ast.Expression, error) {
	node := &ast.BinaryExpr{
		Operator: operator.Kind,
		Left:     left,
		Right:    right,
		Span:     p.file.Span(left.SourceSpan().Start, right.SourceSpan().End),
	}
	if expressionDepth(node) > source.MaxNestingDepth {
		return nil, p.limit("expression exceeds the 64-node nesting limit", node.Span)
	}
	return node, nil
}

func (p *parser) unknownPredicate(operand ast.Expression, start, end int) (ast.Expression, error) {
	node := &ast.UnknownPredicateExpr{Operand: operand, Span: p.file.Span(start, end)}
	if expressionDepth(node) > source.MaxNestingDepth {
		return nil, p.limit("expression exceeds the 64-node nesting limit", node.Span)
	}
	return node, nil
}

func expressionDepth(expression ast.Expression) int {
	switch node := expression.(type) {
	case *ast.UnaryExpr:
		return 1 + expressionDepth(node.Operand)
	case *ast.BinaryExpr:
		return 1 + max(expressionDepth(node.Left), expressionDepth(node.Right))
	case *ast.CallExpr:
		depth := 0
		for _, argument := range node.Arguments {
			depth = max(depth, expressionDepth(argument))
		}
		return 1 + depth
	case *ast.EvidenceValueExpr:
		return 1 + expressionDepth(node.Receiver)
	case *ast.GroupExpr:
		return 1 + expressionDepth(node.Expression)
	case *ast.UnknownPredicateExpr:
		return 1 + expressionDepth(node.Operand)
	default:
		return 1
	}
}

func isComparisonOperator(kind token.Kind) bool {
	switch kind {
	case token.Less, token.LessEqual, token.Greater, token.GreaterEqual, token.KeywordIs:
		return true
	default:
		return false
	}
}

func (p *parser) enter(span source.Span) error {
	p.depth++
	if p.depth > source.MaxNestingDepth {
		p.depth--
		return p.limit("syntax exceeds the 64-level nesting limit", span)
	}
	return nil
}

func (p *parser) leave() { p.depth-- }

func (p *parser) syntax(message string, span source.Span) error {
	return diagnostic.At(diagnostic.SyntaxError, message, span)
}

func (p *parser) limit(message string, span source.Span) error {
	return diagnostic.At(diagnostic.LimitError, message, span)
}

func (p *parser) expect(kind token.Kind, message string) (token.Token, error) {
	if p.check(kind) {
		return p.advance(), nil
	}
	return token.Token{}, p.syntax(message, p.peek().Span)
}

func (p *parser) match(kinds ...token.Kind) bool {
	for _, kind := range kinds {
		if p.check(kind) {
			p.advance()
			return true
		}
	}
	return false
}

func (p *parser) check(kind token.Kind) bool { return p.peek().Kind == kind }

func (p *parser) advance() token.Token {
	current := p.peek()
	if current.Kind != token.EOF {
		p.current++
	}
	return current
}

func (p *parser) previous() token.Token {
	index := p.current - 1
	if index < 0 {
		return p.peek()
	}
	if index >= len(p.tokens) {
		index = len(p.tokens) - 1
	}
	return p.tokens[index]
}

func (p *parser) peek() token.Token {
	if p.current >= len(p.tokens) {
		offset := p.file.Len()
		return token.Token{Kind: token.EOF, Span: p.file.Span(offset, offset)}
	}
	return p.tokens[p.current]
}
