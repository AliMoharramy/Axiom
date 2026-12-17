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

A05 must verify these fixtures with the actual CLI and document reproducible commands. No real financial data or credentials.
