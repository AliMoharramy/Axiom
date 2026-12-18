# Research and evaluation plan

Status: focused preliminary comparison, not a systematic literature review or empirical result.

## Related designs

- [Open Policy Agent — Rego policy language](https://www.openpolicyagent.org/docs/policy-language), accessed 2026-12-16: declarative queries over structured data, including undefined results; built-in errors may be undefined by default, with a strict option. Axiom's candidate instead uses typed Known/Unknown inputs, ordered terminal decisions and explicit evaluation failures.
- [Cedar — Authorization](https://docs.cedarpolicy.com/auth/authorization.html), accessed 2026-12-16: authorization with default deny and forbid overriding permit. Axiom v0.1 uses first-match rules with a mandatory fallback; it intentionally does not grant authorization. Ordering is a design trade-off and must be tested, not a security superiority claim.

Neither comparison establishes novelty. Further work should examine provenance, refinement types, effects, capability security, LMQL and MCP before claiming research contributions or releasing advanced versions.

## Evaluation for the professor

Compare identical synthetic withdrawal scenarios with a small conventional Go conditional baseline that explicitly handles missing identity. Record expected outcomes before testing, actual outcomes, rejected invalid programs, determinism and trace completeness. Describe the added language machinery and trade-offs; no claims of superiority, token savings or production readiness without evidence. Report exact commands, version and limitations, and disclose AI assistance per course policy.

See [conformance expectations](../tests/conformance/README.md).

The A06 preparation includes a [conventional Go comparison test](../examples/baseline/baseline_test.go) for the five valid fixtures and an [academic report](academic/report.md). A06 verification on Windows/amd64 with Go 1.26.0 found all five baseline outcomes matched Axiom and their expected decisions. See the [verification receipt](academic/verification.md) for the exact tested source and limitations. The baseline is intentionally not a general-purpose input validator or authorization engine.
