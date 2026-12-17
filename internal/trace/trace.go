// Package trace defines the deterministic logical decision result.
package trace

import "encoding/json"

type Outcome string

const (
	Allow  Outcome = "allow"
	Deny   Outcome = "deny"
	Review Outcome = "review"
)

type Event struct {
	Rule    int     `json:"rule"`
	Matched *bool   `json:"matched,omitempty"`
	Outcome Outcome `json:"outcome,omitempty"`
	Reason  string  `json:"reason,omitempty"`
}

type Result struct {
	SpecVersion string  `json:"spec_version"`
	Decision    string  `json:"decision"`
	Outcome     Outcome `json:"outcome"`
	Reason      string  `json:"reason"`
	Trace       []Event `json:"trace"`
}

func Marshal(result Result) ([]byte, error) {
	return json.Marshal(result)
}
