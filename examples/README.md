# Offline academic demo fixtures

All values are fictional. Known evidence is fixture-asserted, not authenticated. No payment is executed. Amounts are integer minor units of a single simulated currency.

| Fixture stem | Expected outcome |
|---|---|
| D01-review-missing | review |
| D02-deny-identity | deny |
| D03-deny-amount | deny |
| D04-allow | allow |
| D05-review-first | review |

Use withdrawal.ax with the matching fixtures/*.json files; expected/*.json contains specification-derived expected logical results, not captured execution receipts. Compare decoded JSON objects and preserve trace order.

Negative cases:
- invalid/unchecked-evidence.ax: AX303 during check, exit 3.
- fixtures/invalid-duplicate.json with withdrawal.ax: AX402 during run, exit 2.
- invalid/arithmetic.ax with fixtures/empty.json and decision invalid: AX501 during run, exit 4.

## Observed CLI receipts

Verified locally with Go 1.26.0 by building and executing the Windows CLI binary. Each D01–D05 command exited 0, wrote one newline-terminated JSON result to stdout, and wrote nothing to stderr. The decoded result objects matched the corresponding `expected/*.json` files, including the ordered trace events:

| Fixture | Observed outcome | Trace events | Exit |
|---|---|---|---:|
| D01-review-missing | review | 1:true | 0 |
| D02-deny-identity | deny | 1:false, 2:true | 0 |
| D03-deny-amount | deny | 1:false, 2:false, 3:true | 0 |
| D04-allow | allow | 1:false, 2:false, 3:false, 4:fallback | 0 |
| D05-review-first | review | 1:true | 0 |

`axiom check examples/withdrawal.ax` exited 0 with stdout `OK` plus newline and empty stderr. The supplied negative examples produced no stdout: unchecked evidence printed AX303 and exited 3; duplicate input emitted one JSON AX402 diagnostic to stderr and exited 2; division by zero emitted one JSON AX501 diagnostic with its source span and exited 4. End-to-end tests also observed AX601 for oversized source (exit 3), AX402 for oversized/nested input (exit 2), and AX602 for a bounded acyclic call tree that exceeds the step limit (exit 4).

These are simulated fixture results only. No payment, credentials or network access were involved.
