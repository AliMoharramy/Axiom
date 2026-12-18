package baseline

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/AliMoharramy/Axiom/internal/checker"
	"github.com/AliMoharramy/Axiom/internal/eval"
	"github.com/AliMoharramy/Axiom/internal/host"
	"github.com/AliMoharramy/Axiom/internal/parser"
	"github.com/AliMoharramy/Axiom/internal/source"
)

// conventionalWithdrawal expresses the same ordered policy in ordinary Go.
// It deliberately assumes already validated, synthetic inputs. This is not
// a general input validator, authorization system, or production baseline.
func conventionalWithdrawal(amount int64, identityKnown bool, identityValue bool) string {
	switch {
	case !identityKnown:
		return "review"
	case !identityValue:
		return "deny"
	case amount <= 0:
		return "deny"
	default:
		return "allow"
	}
}

func TestConventionalGoAndAxiomWithdrawal(t *testing.T) {
	programBytes, err := os.ReadFile("../withdrawal.ax")
	if err != nil {
		t.Fatal(err)
	}
	syntax, err := parser.Parse(source.New("withdrawal.ax", string(programBytes)))
	if err != nil {
		t.Fatal(err)
	}
	program, err := checker.Check(syntax)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		stem string
		want string
	}{
		{"D01-review-missing", "review"},
		{"D02-deny-identity", "deny"},
		{"D03-deny-amount", "deny"},
		{"D04-allow", "allow"},
		{"D05-review-first", "review"},
	}
	for _, tc := range cases {
		t.Run(tc.stem, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "fixtures", tc.stem+".json"))
			if err != nil {
				t.Fatal(err)
			}
			var fixture struct {
				Amount   int64 `json:"amount"`
				Identity struct {
					State string `json:"state"`
					Value bool   `json:"value"`
				} `json:"identity"`
			}
			if err := json.Unmarshal(data, &fixture); err != nil {
				t.Fatal(err)
			}
			if fixture.Identity.State != "known" && fixture.Identity.State != "unknown" {
				t.Fatal("baseline fixture has unsupported evidence state")
			}
			baseline := conventionalWithdrawal(fixture.Amount, fixture.Identity.State == "known", fixture.Identity.Value)
			inputs, err := host.Decode(program, "withdrawal", data)
			if err != nil {
				t.Fatal(err)
			}
			actual, err := eval.Evaluate(program, "withdrawal", inputs)
			if err != nil {
				t.Fatal(err)
			}
			if actual == nil || baseline != tc.want || string(actual.Outcome) != tc.want {
				t.Fatalf("baseline=%s, axiom=%+v, expected=%s", baseline, actual, tc.want)
			}
			t.Logf("baseline=%s axiom=%s trace_events=%d", baseline, actual.Outcome, len(actual.Trace))
		})
	}
}
