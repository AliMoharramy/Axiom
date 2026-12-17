// Package host strictly decodes explicitly selected synthetic fixture input.
package host

import (
	"sort"
	"strconv"
	"strings"

	"github.com/AliMoharramy/Axiom/internal/ast"
	"github.com/AliMoharramy/Axiom/internal/checker"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/source"
	"github.com/AliMoharramy/Axiom/internal/value"
)

const maxJSONDepth = 16

// Decode validates one complete JSON object against a checked decision's
// parameter signature. It constructs Known evidence only for explicit
// synthetic input fields.
func Decode(program *checker.CheckedProgram, decisionName string, data []byte) (map[string]value.Value, error) {
	if program == nil || !program.IsChecked() {
		return nil, diagnostic.WithoutSpan(diagnostic.RuntimeInvariantError, "invalid checked program")
	}
	checkedAST := program.Program()
	if checkedAST == nil {
		return nil, diagnostic.WithoutSpan(diagnostic.RuntimeInvariantError, "invalid checked program")
	}
	var decision *ast.DecisionDecl
	for _, declaration := range checkedAST.Declarations {
		if candidate, ok := declaration.(*ast.DecisionDecl); ok && candidate.Name == decisionName {
			decision = candidate
			break
		}
	}
	if decision == nil {
		return nil, diagnostic.WithoutSpan(diagnostic.LookupError, "unknown decision")
	}
	if len(data) > source.MaxSourceBytes {
		return nil, hostError("host input exceeds the 65536-byte limit")
	}
	root, err := parseJSON(data)
	if err != nil {
		if err == errJSONLimit {
			return nil, hostError("host JSON exceeds the 16-level nesting limit")
		}
		return nil, hostError("invalid host JSON")
	}
	if root.kind != jsonObject {
		return nil, hostError("host input must be a JSON object")
	}
	if err := exactFields(root.object, parameterNames(decision.Parameters)); err != nil {
		return nil, hostError("host input fields do not match the decision parameters")
	}
	values := make(map[string]value.Value, len(decision.Parameters))
	for _, parameter := range decision.Parameters {
		field := root.object[parameter.Name]
		runtimeType, element, ok := typeKinds(parameter.Type)
		if !ok {
			return nil, diagnostic.WithoutSpan(diagnostic.RuntimeInvariantError, "invalid checked decision signature")
		}
		decoded, err := decodeValue(field, runtimeType, element)
		if err != nil {
			return nil, hostError("host input value does not match the decision parameter type")
		}
		values[parameter.Name] = decoded
	}
	return values, nil
}

func parameterNames(parameters []ast.Parameter) []string {
	names := make([]string, len(parameters))
	for index, parameter := range parameters {
		names[index] = parameter.Name
	}
	return names
}

func exactFields(object map[string]jsonValue, expected []string) error {
	wanted := make(map[string]struct{}, len(expected))
	for _, key := range expected {
		wanted[key] = struct{}{}
	}
	actual := make([]string, 0, len(object))
	for key := range object {
		actual = append(actual, key)
	}
	sort.Strings(actual)
	for _, key := range actual {
		if _, ok := wanted[key]; !ok {
			return errInvalidJSON
		}
	}
	for _, key := range expected {
		if _, ok := object[key]; !ok {
			return errInvalidJSON
		}
	}
	return nil
}

func typeKinds(typ ast.Type) (value.Kind, value.Kind, bool) {
	switch typ.Kind {
	case ast.IntType:
		return value.IntKind, value.InvalidKind, true
	case ast.BoolType:
		return value.BoolKind, value.InvalidKind, true
	case ast.TextType:
		return value.TextKind, value.InvalidKind, true
	case ast.EvidenceType:
		if typ.Element == nil {
			return value.InvalidKind, value.InvalidKind, false
		}
		element, _, ok := typeKinds(*typ.Element)
		if !ok || (element != value.IntKind && element != value.BoolKind && element != value.TextKind) {
			return value.InvalidKind, value.InvalidKind, false
		}
		return value.EvidenceKind, element, true
	default:
		return value.InvalidKind, value.InvalidKind, false
	}
}

func decodeValue(input jsonValue, kind, element value.Kind) (value.Value, error) {
	switch kind {
	case value.IntKind:
		if input.kind != jsonNumber {
			return value.Value{}, errInvalidJSON
		}
		number := input.number.String()
		if strings.ContainsAny(number, ".eE") {
			return value.Value{}, errInvalidJSON
		}
		integer, err := strconv.ParseInt(number, 10, 64)
		if err != nil {
			return value.Value{}, errInvalidJSON
		}
		return value.Int(integer), nil
	case value.BoolKind:
		if input.kind != jsonBool {
			return value.Value{}, errInvalidJSON
		}
		return value.Bool(input.bool), nil
	case value.TextKind:
		if input.kind != jsonString {
			return value.Value{}, errInvalidJSON
		}
		return value.Text(input.text)
	case value.EvidenceKind:
		return decodeEvidence(input, element)
	default:
		return value.Value{}, errInvalidJSON
	}
}

func decodeEvidence(input jsonValue, element value.Kind) (value.Value, error) {
	if input.kind != jsonObject {
		return value.Value{}, errInvalidJSON
	}
	stateField, exists := input.object["state"]
	if !exists || stateField.kind != jsonString {
		return value.Value{}, errInvalidJSON
	}
	switch stateField.text {
	case "known":
		if err := exactFields(input.object, []string{"state", "value", "source", "reference"}); err != nil {
			return value.Value{}, err
		}
		payload, err := decodeValue(input.object["value"], element, value.InvalidKind)
		if err != nil {
			return value.Value{}, err
		}
		sourceName, ok := stringField(input.object["source"])
		if !ok {
			return value.Value{}, errInvalidJSON
		}
		reference, ok := stringField(input.object["reference"])
		if !ok {
			return value.Value{}, errInvalidJSON
		}
		return value.KnownEvidence(element, payload, sourceName, reference)
	case "unknown":
		if err := exactFields(input.object, []string{"state", "reason"}); err != nil {
			return value.Value{}, err
		}
		reason, ok := stringField(input.object["reason"])
		if !ok || (reason != "missing" && reason != "rejected" && reason != "unavailable") {
			return value.Value{}, errInvalidJSON
		}
		return value.UnknownEvidence(element, reason)
	default:
		return value.Value{}, errInvalidJSON
	}
}

func stringField(input jsonValue) (string, bool) {
	if input.kind != jsonString || len(input.text) > source.MaxDecodedTextBytes {
		return "", false
	}
	return input.text, true
}

func hostError(message string) *diagnostic.Diagnostic {
	return diagnostic.WithoutSpan(diagnostic.HostInputError, message)
}
