package ast

import (
	"github.com/AliMoharramy/Axiom/internal/source"
	"github.com/AliMoharramy/Axiom/internal/token"
)

type TypeKind uint8

const (
	IntType TypeKind = iota + 1
	BoolType
	TextType
	UnitType
	EvidenceType
)

type Node interface {
	SourceSpan() source.Span
}

type Declaration interface {
	Node
	declarationNode()
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

type Program struct {
	Declarations []Declaration
	Span         source.Span
}

func (n *Program) SourceSpan() source.Span { return n.Span }

type Parameter struct {
	Name string
	Type Type
	Span source.Span
}

func (n Parameter) SourceSpan() source.Span { return n.Span }

type Type struct {
	Kind    TypeKind
	Element *Type
	Span    source.Span
}

func (n Type) SourceSpan() source.Span { return n.Span }

type FunctionDecl struct {
	Name       string
	NameSpan   source.Span
	Parameters []Parameter
	Result     Type
	Body       *Block
	Span       source.Span
}

func (n *FunctionDecl) SourceSpan() source.Span { return n.Span }
func (*FunctionDecl) declarationNode()          {}

type DecisionDecl struct {
	Name       string
	NameSpan   source.Span
	Parameters []Parameter
	Rules      []Rule
	Fallback   Outcome
	Span       source.Span
}

func (n *DecisionDecl) SourceSpan() source.Span { return n.Span }
func (*DecisionDecl) declarationNode()          {}

type Rule struct {
	Condition Expression
	Outcome   Outcome
	Span      source.Span
}

func (n Rule) SourceSpan() source.Span { return n.Span }

type OutcomeKind uint8

const (
	AllowOutcome OutcomeKind = iota + 1
	DenyOutcome
	ReviewOutcome
)

type Outcome struct {
	Kind   OutcomeKind
	Reason string
	Span   source.Span
}

func (n Outcome) SourceSpan() source.Span { return n.Span }

type Block struct {
	Statements []Statement
	Span       source.Span
}

func (n *Block) SourceSpan() source.Span { return n.Span }

type LetStmt struct {
	Name        string
	NameSpan    source.Span
	Annotation  *Type
	Initializer Expression
	Span        source.Span
}

func (n *LetStmt) SourceSpan() source.Span { return n.Span }
func (*LetStmt) statementNode()            {}

type ReturnStmt struct {
	Value Expression
	Span  source.Span
}

func (n *ReturnStmt) SourceSpan() source.Span { return n.Span }
func (*ReturnStmt) statementNode()            {}

type IfStmt struct {
	Condition Expression
	Then      *Block
	Else      *Block
	Span      source.Span
}

func (n *IfStmt) SourceSpan() source.Span { return n.Span }
func (*IfStmt) statementNode()            {}

type LiteralExpr struct {
	Value any
	Kind  TypeKind
	Span  source.Span
}

func (n *LiteralExpr) SourceSpan() source.Span { return n.Span }
func (*LiteralExpr) expressionNode()           {}

type IdentifierExpr struct {
	Name string
	Span source.Span
}

func (n *IdentifierExpr) SourceSpan() source.Span { return n.Span }
func (*IdentifierExpr) expressionNode()           {}

type UnaryExpr struct {
	Operator token.Kind
	Operand  Expression
	Span     source.Span
}

func (n *UnaryExpr) SourceSpan() source.Span { return n.Span }
func (*UnaryExpr) expressionNode()           {}

type BinaryExpr struct {
	Operator token.Kind
	Left     Expression
	Right    Expression
	Span     source.Span
}

func (n *BinaryExpr) SourceSpan() source.Span { return n.Span }
func (*BinaryExpr) expressionNode()           {}

type CallExpr struct {
	Callee    string
	NameSpan  source.Span
	Arguments []Expression
	Span      source.Span
}

func (n *CallExpr) SourceSpan() source.Span { return n.Span }
func (*CallExpr) expressionNode()           {}

type EvidenceValueExpr struct {
	Receiver *IdentifierExpr
	Span     source.Span
}

func (n *EvidenceValueExpr) SourceSpan() source.Span { return n.Span }
func (*EvidenceValueExpr) expressionNode()           {}

type GroupExpr struct {
	Expression Expression
	Span       source.Span
}

func (n *GroupExpr) SourceSpan() source.Span { return n.Span }
func (*GroupExpr) expressionNode()           {}

type UnknownPredicateExpr struct {
	Operand Expression
	Span    source.Span
}

func (n *UnknownPredicateExpr) SourceSpan() source.Span { return n.Span }
func (*UnknownPredicateExpr) expressionNode()           {}
