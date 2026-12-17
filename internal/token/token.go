package token

import "github.com/AliMoharramy/Axiom/internal/source"

type Kind uint8

const (
	Illegal Kind = iota
	EOF
	Identifier
	Integer
	String

	KeywordFn
	KeywordDecision
	KeywordLet
	KeywordReturn
	KeywordIf
	KeywordElse
	KeywordWhen
	KeywordOtherwise
	KeywordAllow
	KeywordDeny
	KeywordReview
	KeywordBecause
	KeywordIs
	KeywordUnknown
	KeywordTrue
	KeywordFalse
	KeywordInt
	KeywordBool
	KeywordText
	KeywordUnit
	KeywordEvidence
	KeywordValue

	LeftParen
	RightParen
	LeftBrace
	RightBrace
	Comma
	Colon
	Semicolon
	Dot
	Arrow
	Assign
	Plus
	Minus
	Star
	Slash
	Bang
	Equal
	NotEqual
	Less
	LessEqual
	Greater
	GreaterEqual
	And
	Or
)

var keywords = map[string]Kind{
	"fn":        KeywordFn,
	"decision":  KeywordDecision,
	"let":       KeywordLet,
	"return":    KeywordReturn,
	"if":        KeywordIf,
	"else":      KeywordElse,
	"when":      KeywordWhen,
	"otherwise": KeywordOtherwise,
	"allow":     KeywordAllow,
	"deny":      KeywordDeny,
	"review":    KeywordReview,
	"because":   KeywordBecause,
	"is":        KeywordIs,
	"unknown":   KeywordUnknown,
	"true":      KeywordTrue,
	"false":     KeywordFalse,
	"Int":       KeywordInt,
	"Bool":      KeywordBool,
	"Text":      KeywordText,
	"Unit":      KeywordUnit,
	"Evidence":  KeywordEvidence,
	"value":     KeywordValue,
}

var names = map[Kind]string{
	Illegal: "illegal", EOF: "EOF", Identifier: "identifier", Integer: "integer", String: "string",
	KeywordFn: "fn", KeywordDecision: "decision", KeywordLet: "let", KeywordReturn: "return",
	KeywordIf: "if", KeywordElse: "else", KeywordWhen: "when", KeywordOtherwise: "otherwise",
	KeywordAllow: "allow", KeywordDeny: "deny", KeywordReview: "review", KeywordBecause: "because",
	KeywordIs: "is", KeywordUnknown: "unknown", KeywordTrue: "true", KeywordFalse: "false",
	KeywordInt: "Int", KeywordBool: "Bool", KeywordText: "Text", KeywordUnit: "Unit",
	KeywordEvidence: "Evidence", KeywordValue: "value",
	LeftParen: "(", RightParen: ")", LeftBrace: "{", RightBrace: "}", Comma: ",",
	Colon: ":", Semicolon: ";", Dot: ".", Arrow: "->", Assign: "=", Plus: "+", Minus: "-",
	Star: "*", Slash: "/", Bang: "!", Equal: "==", NotEqual: "!=", Less: "<",
	LessEqual: "<=", Greater: ">", GreaterEqual: ">=", And: "&&", Or: "||",
}

func Keyword(word string) (Kind, bool) {
	kind, ok := keywords[word]
	return kind, ok
}

func (k Kind) String() string {
	if name, ok := names[k]; ok {
		return name
	}
	return "illegal"
}

type Token struct {
	Kind    Kind
	Lexeme  string
	Literal any
	Span    source.Span
}
