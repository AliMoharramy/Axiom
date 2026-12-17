package diagnostic

import (
	"fmt"

	"github.com/AliMoharramy/Axiom/internal/source"
)

const (
	LexicalError          = "AX101"
	SyntaxError           = "AX201"
	TypeError             = "AX301"
	NameError             = "AX302"
	EvidenceError         = "AX303"
	FlowError             = "AX304"
	ReasonError           = "AX305"
	LookupError           = "AX401"
	HostInputError        = "AX402"
	ArithmeticError       = "AX501"
	RuntimeInvariantError = "AX502"
	LimitError            = "AX601"
	EvaluationLimitError  = "AX602"
)

// Diagnostic is a stable machine-readable compiler error.
type Diagnostic struct {
	Code    string       "json:\"code\""
	Message string       "json:\"message\""
	Span    *source.Span "json:\"span\""
}

func At(code, message string, span source.Span) *Diagnostic {
	return &Diagnostic{Code: code, Message: message, Span: &span}
}

func WithoutSpan(code, message string) *Diagnostic {
	return &Diagnostic{Code: code, Message: message}
}

func (d *Diagnostic) Error() string {
	if d.Span == nil {
		return fmt.Sprintf("%s: %s", d.Code, d.Message)
	}
	return fmt.Sprintf("%s at %d:%d: %s", d.Code, d.Span.Line, d.Span.Column, d.Message)
}
