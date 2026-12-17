package value_test

import (
	"strings"
	"testing"

	"github.com/AliMoharramy/Axiom/internal/value"
)

func TestScalarValuesRetainExactKinds(t *testing.T) {
	integer := value.Int(-42)
	if got, ok := integer.Int(); !ok || got != -42 || integer.Kind() != value.IntKind {
		t.Fatalf("Int value = (%d, %t, %v)", got, ok, integer.Kind())
	}
	boolean := value.Bool(false)
	if got, ok := boolean.Bool(); !ok || got || boolean.Kind() != value.BoolKind {
		t.Fatalf("Bool value = (%t, %t, %v)", got, ok, boolean.Kind())
	}
	text, err := value.Text("fixture text")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := text.Text(); !ok || got != "fixture text" || text.Kind() != value.TextKind {
		t.Fatalf("Text value = (%q, %t, %v)", got, ok, text.Kind())
	}
	if value.Unit().Kind() != value.UnitKind {
		t.Fatal("Unit has the wrong kind")
	}
	var zero value.Value
	if _, ok := zero.Int(); ok {
		t.Fatal("zero-value runtime value is valid Int")
	}
}

func TestEvidencePreservesKnownAndUnknownMetadata(t *testing.T) {
	knownPayload := value.Bool(false)
	known, err := value.KnownEvidence(value.BoolKind, knownPayload, "demo-fixture", "identity-001")
	if err != nil {
		t.Fatal(err)
	}
	knownEvidence, ok := known.Evidence()
	if !ok || known.Kind() != value.EvidenceKind || knownEvidence.State() != value.EvidenceKnown || knownEvidence.Element() != value.BoolKind {
		t.Fatalf("known evidence = (%t, %v, %v, %v)", ok, known.Kind(), knownEvidence.State(), knownEvidence.Element())
	}
	gotPayload, ok := knownEvidence.KnownValue()
	if !ok {
		t.Fatal("known evidence has no value")
	}
	if got, ok := gotPayload.Bool(); !ok || got {
		t.Fatalf("known false payload = (%t, %t)", got, ok)
	}
	if sourceName, reference := knownEvidence.Metadata(); sourceName != "demo-fixture" || reference != "identity-001" {
		t.Fatalf("known metadata = (%q, %q)", sourceName, reference)
	}

	unknown, err := value.UnknownEvidence(value.BoolKind, "missing")
	if err != nil {
		t.Fatal(err)
	}
	unknownEvidence, ok := unknown.Evidence()
	if !ok || unknownEvidence.State() != value.EvidenceUnknown || unknownEvidence.Element() != value.BoolKind || unknownEvidence.UnknownReason() != "missing" {
		t.Fatalf("unknown evidence = (%t, %v, %v, %q)", ok, unknownEvidence.State(), unknownEvidence.Element(), unknownEvidence.UnknownReason())
	}
	if _, ok := unknownEvidence.KnownValue(); ok {
		t.Fatal("Unknown evidence exposes a Known value")
	}
}

func TestEvidenceConstructorsRejectInvalidPayloads(t *testing.T) {
	if _, err := value.KnownEvidence(value.BoolKind, value.Int(1), "demo-fixture", "identity-001"); err == nil {
		t.Fatal("Known evidence accepted a mismatched scalar")
	}
	if _, err := value.KnownEvidence(value.UnitKind, value.Unit(), "demo-fixture", "identity-001"); err == nil {
		t.Fatal("Known evidence accepted Unit")
	}
	if _, err := value.KnownEvidence(value.BoolKind, value.Bool(true), " ", "identity-001"); err == nil {
		t.Fatal("Known evidence accepted empty source metadata")
	}
	if _, err := value.UnknownEvidence(value.BoolKind, ""); err == nil {
		t.Fatal("Unknown evidence accepted an empty reason")
	}
}

func TestTextAndMetadataRespectDecodedByteLimit(t *testing.T) {
	accepted, err := value.Text(strings.Repeat("é", 2048))
	if err != nil || accepted.Kind() != value.TextKind {
		t.Fatalf("4096-byte Text rejected: %v", err)
	}
	if _, err := value.Text(strings.Repeat("é", 2049)); err == nil {
		t.Fatal("4098-byte Text was accepted")
	}
	if _, err := value.KnownEvidence(value.IntKind, value.Int(1), "s", strings.Repeat("r", 4097)); err == nil {
		t.Fatal("oversized metadata was accepted")
	}
}
