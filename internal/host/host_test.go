package host

import (
	"errors"
	"strings"
	"testing"

	"github.com/AliMoharramy/Axiom/internal/checker"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/parser"
	"github.com/AliMoharramy/Axiom/internal/source"
	"github.com/AliMoharramy/Axiom/internal/value"
)

const decisionSource = `decision d(amount: Int, identity: Evidence<Bool>, note: Text) {
	when identity is unknown { review because "missing"; }
	otherwise { allow because "ready"; }
}`

func checkedDecision(t *testing.T, text string) *checker.CheckedProgram {
	t.Helper()
	program, err := parser.Parse(source.New("host.ax", text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	checked, err := checker.Check(program)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	return checked
}

func requireHostCode(t *testing.T, err error, code string) *diagnostic.Diagnostic {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s diagnostic", code)
	}
	var got *diagnostic.Diagnostic
	if !errors.As(err, &got) || got.Code != code {
		t.Fatalf("diagnostic = %v, want %s", err, code)
	}
	return got
}

func TestDecodeTypedSyntheticEvidenceAndPreciseIntegers(t *testing.T) {
	checked := checkedDecision(t, decisionSource)
	input := `{"amount":9223372036854775807,"identity":{"state":"known","value":false,"source":"demo-fixture","reference":"identity-001"},"note":"ok"}`
	values, err := Decode(checked, "d", []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := values["amount"].Int(); !ok || got != int64(^uint64(0)>>1) {
		t.Fatalf("amount = (%d, %t)", got, ok)
	}
	evidence, ok := values["identity"].Evidence()
	if !ok || evidence.State() != value.EvidenceKnown || evidence.Element() != value.BoolKind {
		t.Fatalf("identity evidence = (%t, %v, %v)", ok, evidence.State(), evidence.Element())
	}
	known, ok := evidence.KnownValue()
	if !ok {
		t.Fatal("known payload is missing")
	}
	if got, ok := known.Bool(); !ok || got {
		t.Fatalf("known false payload = (%t, %t)", got, ok)
	}
	if sourceName, reference := evidence.Metadata(); sourceName != "demo-fixture" || reference != "identity-001" {
		t.Fatalf("metadata = (%q, %q)", sourceName, reference)
	}

	input = `{"amount":-9223372036854775808,"identity":{"state":"unknown","reason":"rejected"},"note":""}`
	values, err = Decode(checked, "d", []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := values["amount"].Int(); !ok || got != -1<<63 {
		t.Fatalf("minimum amount = (%d, %t)", got, ok)
	}
	evidence, _ = values["identity"].Evidence()
	if evidence.State() != value.EvidenceUnknown || evidence.UnknownReason() != "rejected" {
		t.Fatalf("unknown evidence = (%v, %q)", evidence.State(), evidence.UnknownReason())
	}
}

func TestDecodeRejectsHostConformanceErrors(t *testing.T) {
	checked := checkedDecision(t, decisionSource)
	base := `"identity":{"state":"unknown","reason":"missing"},"note":""`
	tests := []struct {
		name  string
		input string
		code  string
	}{
		{"fractional integer H01", `{"amount":1.0,` + base + `}`, diagnostic.HostInputError},
		{"exponent integer H01", `{"amount":1e0,` + base + `}`, diagnostic.HostInputError},
		{"out of range integer H01", `{"amount":9223372036854775808,` + base + `}`, diagnostic.HostInputError},
		{"string instead of integer H01", `{"amount":"1",` + base + `}`, diagnostic.HostInputError},
		{"missing parameter H02", `{"amount":1,"identity":{"state":"unknown","reason":"missing"}}`, diagnostic.HostInputError},
		{"extra parameter H02", `{"amount":1,"identity":{"state":"unknown","reason":"missing"},"note":"","extra":false}`, diagnostic.HostInputError},
		{"duplicate parameter H02", `{"amount":1,"amount":2,"identity":{"state":"unknown","reason":"missing"},"note":""}`, diagnostic.HostInputError},
		{"nested duplicate key", `{"amount":1,"identity":{"state":"unknown","reason":"missing","extra":{"x":1,"x":2}},"note":""}`, diagnostic.HostInputError},
		{"known evidence missing reference H03", `{"amount":1,"identity":{"state":"known","value":false,"source":"demo-fixture"},"note":""}`, diagnostic.HostInputError},
		{"known evidence wrong payload type H03", `{"amount":1,"identity":{"state":"known","value":1,"source":"demo-fixture","reference":"r"},"note":""}`, diagnostic.HostInputError},
		{"known evidence extra field H03", `{"amount":1,"identity":{"state":"known","value":false,"source":"demo-fixture","reference":"r","extra":0},"note":""}`, diagnostic.HostInputError},
		{"known evidence null payload H03", `{"amount":1,"identity":{"state":"known","value":null,"source":"demo-fixture","reference":"r"},"note":""}`, diagnostic.HostInputError},
		{"unknown evidence with value H04", `{"amount":1,"identity":{"state":"unknown","reason":"missing","value":false},"note":""}`, diagnostic.HostInputError},
		{"unknown evidence reason code H04", `{"amount":1,"identity":{"state":"unknown","reason":"other"},"note":""}`, diagnostic.HostInputError},
		{"null input H02", `{"amount":null,"identity":{"state":"unknown","reason":"missing"},"note":""}`, diagnostic.HostInputError},
		{"trailing JSON document H05", `{"amount":1,"identity":{"state":"unknown","reason":"missing"},"note":""} {}`, diagnostic.HostInputError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Decode(checked, "d", []byte(test.input))
			requireHostCode(t, err, test.code)
		})
	}
}

func TestDecodeRejectsInvalidUTF8AndUnknownDecision(t *testing.T) {
	checked := checkedDecision(t, decisionSource)
	valid := []byte(`{"amount":1,"identity":{"state":"unknown","reason":"missing"},"note":""}`)
	invalid := append(append([]byte(nil), valid...), 0xff)
	_, err := Decode(checked, "d", invalid)
	requireHostCode(t, err, diagnostic.HostInputError)
	_, err = Decode(checked, "missing", valid)
	requireHostCode(t, err, diagnostic.LookupError)
}

func TestDecodeEnforcesFileAndDecodedTextBoundaries(t *testing.T) {
	checked := checkedDecision(t, decisionSource)
	text := strings.Repeat("x", source.MaxDecodedTextBytes)
	input := []byte(`{"amount":0,"identity":{"state":"unknown","reason":"missing"},"note":"` + text + `"}`)
	if len(input) > source.MaxSourceBytes {
		t.Fatalf("test fixture exceeds input limit: %d bytes", len(input))
	}
	if _, err := Decode(checked, "d", input); err != nil {
		t.Fatalf("exact decoded text limit rejected: %v", err)
	}
	tooLongText := `{"amount":0,"identity":{"state":"unknown","reason":"missing"},"note":"` + text + `x"}`
	_, err := Decode(checked, "d", []byte(tooLongText))
	requireHostCode(t, err, diagnostic.HostInputError)

	padded := append([]byte(`{"amount":0,"identity":{"state":"unknown","reason":"missing"},"note":""}`), []byte(strings.Repeat(" ", source.MaxSourceBytes-len(`{"amount":0,"identity":{"state":"unknown","reason":"missing"},"note":""}`)))...)
	if len(padded) != source.MaxSourceBytes {
		t.Fatalf("padded fixture length = %d", len(padded))
	}
	if _, err := Decode(checked, "d", padded); err != nil {
		t.Fatalf("exact host input limit rejected: %v", err)
	}
	padded = append(padded, ' ')
	_, err = Decode(checked, "d", padded)
	requireHostCode(t, err, diagnostic.HostInputError)
}

func TestJSONParserEnforcesInclusiveNestingLimit(t *testing.T) {
	for _, depth := range []int{1, 16} {
		input := strings.Repeat("[", depth) + `0` + strings.Repeat("]", depth)
		if _, err := parseJSON([]byte(input)); err != nil {
			t.Fatalf("depth %d rejected: %v", depth, err)
		}
	}
	input := strings.Repeat("[", 17) + `0` + strings.Repeat("]", 17)
	if _, err := parseJSON([]byte(input)); err == nil {
		t.Fatal("depth 17 was accepted")
	}
}

func TestDecodeRejectsNilAndZeroCheckedPrograms(t *testing.T) {
	var zero checker.CheckedProgram
	_, err := Decode(nil, "d", []byte(`{}`))
	requireHostCode(t, err, diagnostic.RuntimeInvariantError)
	_, err = Decode(&zero, "d", []byte(`{}`))
	requireHostCode(t, err, diagnostic.RuntimeInvariantError)
}

func FuzzDecodeDoesNotPanicOnHostileJSON(f *testing.F) {
	checked, err := parser.Parse(source.New("host-fuzz.ax", decisionSource))
	if err != nil {
		f.Fatal(err)
	}
	checkedProgram, err := checker.Check(checked)
	if err != nil {
		f.Fatal(err)
	}
	for _, seed := range []string{
		`{"amount":1,"identity":{"state":"unknown","reason":"missing"},"note":"ok"}`,
		`{"amount":1,"amount":2}`,
		`{"identity":{"state":"known","value":false,"source":"s","reference":"r"}`,
		`{"nested":[[[[[null]]]]]}`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > source.MaxSourceBytes+1 {
			t.Skip()
		}
		_, _ = Decode(checkedProgram, "d", input)
	})
}
