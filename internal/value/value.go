// Package value defines immutable runtime values. Evidence constructors are
// intended for the trusted synthetic host-input adapter; source evaluation
// only passes existing evidence values through bindings, calls, and returns.
package value

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/AliMoharramy/Axiom/internal/source"
)

type Kind uint8

const (
	InvalidKind Kind = iota
	IntKind
	BoolKind
	TextKind
	UnitKind
	EvidenceKind
)

type EvidenceState uint8

const (
	EvidenceInvalid EvidenceState = iota
	EvidenceUnknown
	EvidenceKnown
)

var errInvalidValue = errors.New("invalid runtime value")

// Value is an immutable tagged runtime value. Its zero value is invalid.
type Value struct {
	kind     Kind
	integer  int64
	boolean  bool
	text     string
	evidence *Evidence
}

// Evidence stores a scalar element type and either a Known payload with its
// synthetic fixture metadata or an Unknown reason.
type Evidence struct {
	element   Kind
	state     EvidenceState
	value     Value
	source    string
	reference string
	reason    string
}

func Int(integer int64) Value { return Value{kind: IntKind, integer: integer} }

func Bool(boolean bool) Value { return Value{kind: BoolKind, boolean: boolean} }

func Unit() Value { return Value{kind: UnitKind} }

// Text creates a UTF-8 Text value within the v0.1 decoded-text limit.
func Text(text string) (Value, error) {
	if !utf8.ValidString(text) || len(text) > source.MaxDecodedTextBytes {
		return Value{}, errInvalidValue
	}
	return Value{kind: TextKind, text: text}, nil
}

func (v Value) Kind() Kind { return v.kind }

func (v Value) Int() (int64, bool) { return v.integer, v.kind == IntKind }

func (v Value) Bool() (bool, bool) { return v.boolean, v.kind == BoolKind }

func (v Value) Text() (string, bool) { return v.text, v.kind == TextKind }

func (v Value) Evidence() (Evidence, bool) {
	if v.kind != EvidenceKind || v.evidence == nil {
		return Evidence{}, false
	}
	return *v.evidence, true
}

func (e Evidence) State() EvidenceState { return e.state }

func (e Evidence) Element() Kind { return e.element }

func (e Evidence) KnownValue() (Value, bool) {
	return e.value, e.state == EvidenceKnown
}

func (e Evidence) Metadata() (string, string) {
	if e.state != EvidenceKnown {
		return "", ""
	}
	return e.source, e.reference
}

func (e Evidence) UnknownReason() string {
	if e.state != EvidenceUnknown {
		return ""
	}
	return e.reason
}

// KnownEvidence creates evidence from an explicitly trusted synthetic input.
func KnownEvidence(element Kind, payload Value, sourceName, reference string) (Value, error) {
	if !scalar(element) || payload.kind != element || !validMetadata(sourceName) || !validMetadata(reference) {
		return Value{}, errInvalidValue
	}
	return Value{
		kind: EvidenceKind,
		evidence: &Evidence{
			element:   element,
			state:     EvidenceKnown,
			value:     payload,
			source:    sourceName,
			reference: reference,
		},
	}, nil
}

// UnknownEvidence creates an explicitly tagged Unknown host value.
func UnknownEvidence(element Kind, reason string) (Value, error) {
	if !scalar(element) || !utf8.ValidString(reason) || strings.TrimSpace(reason) == "" || len(reason) > source.MaxDecodedTextBytes {
		return Value{}, errInvalidValue
	}
	return Value{
		kind: EvidenceKind,
		evidence: &Evidence{
			element: element,
			state:   EvidenceUnknown,
			reason:  reason,
		},
	}, nil
}

func scalar(kind Kind) bool {
	return kind == IntKind || kind == BoolKind || kind == TextKind
}

func validMetadata(text string) bool {
	return utf8.ValidString(text) && strings.TrimSpace(text) != "" && len(text) <= source.MaxDecodedTextBytes
}
