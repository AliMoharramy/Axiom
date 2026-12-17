# v0.1 conformance expectations

Status: specification fixtures. A02 adds executable frontend and nesting tests; A03 adds checker tests; A04 adds runtime, evidence, trace and host JSON tests; A05 adds end-to-end tests that build and execute the CLI against D01–D05 and the supplied invalid examples. The table defines expected behavior; observed local CLI receipts are recorded in [the demo README](../../examples/README.md). Each program is checked as a whole; expected error codes refer to the first failing phase.

## Fintech fixture

Use [withdrawal.ax](../../examples/withdrawal.ax). Inputs below are synthetic; known references use source "demo-fixture" and reference "identity-001".

| ID | amount | identity | Expected | Matched trace (rule:result) |
|---|---:|---|---|---|
| D01 | 100 | unknown missing | review | 1:true |
| D02 | 100 | known false | deny | 1:false, 2:true |
| D03 | 0 | known true | deny | 1:false, 2:false, 3:true |
| D04 | 100 | known true | allow | 1:false, 2:false, 3:false, 4:fallback |
| D05 | -1 | unknown rejected | review | 1:true |

D05 intentionally demonstrates rule ordering, not a financial approval guarantee. Repeat D04 with identical inputs and compare decoded output.

## Language cases

| ID | Source fragment / scenario | Expected |
|---|---|---|
| L01 | fn f() -> Int { return 2 + 3 * 4; } | 14 when called by a decision guard |
| L02 | fn f() -> Int { return -7 / 3; } | -2 |
| L03 | fn f() -> Bool { return false && (1 / 0 == 0); } | false |
| L04 | fn f(x: Evidence<Bool>) -> Bool { if x is unknown { return false; } else { return x.value; } } | accepts; known false/unknown both return false by explicit code |
| L05 | fn f(x: Evidence<Bool>) -> Bool { return x.value; } | AX303 |
| L06 | fn f() -> Int { return true; } | AX301 |
| L07 | fn f() -> Int { return f(); } | AX304 |
| L08 | fn f() -> Int { if true { return 1; } } | AX304 |
| L09 | fn f() -> Int { return 9223372036854775808; } | AX101 |
| L10 | decision d() { when true { allow because "ok"; } } | AX201 |
| L11 | decision d() { otherwise { allow because " "; } } | AX305 |
| L12 | decision d() { when 1 / 0 == 0 { allow because "ok"; } otherwise { deny because "fallback"; } } | AX501; no result |
| L13 | fn f() -> Bool { return Known(true); } | AX302 |
| L14 | fn f() -> Int { let a = 1; let a = 2; return a; } | AX302 |
| L15 | fn f() -> Int { return 1; return 2; } | AX304 |
| L16 | decision d() { when 9223372036854775807 + 1 > 0 { allow because "ok"; } otherwise { deny because "fallback"; } } | AX501 |
| L17 | fn f(x: Evidence<Bool>) -> Bool { if x is unknown { return false; } else { let x = true; return x; } } | accepts; shadowed binding distinct |
| L18 | fn f(x: Evidence<Bool>) -> Bool { if x is unknown { return false; } return x.value; } | AX303 (deliberately conservative join rule) |

For successful function-only fragments, append a decision with a guard comparing the call result to the expected scalar and assert the resulting outcome. For evidence arguments, use typed decision parameters.

## Input and limit cases

| ID | Scenario | Expected |
|---|---|---|
| H01 | amount 1.0, 1e0, out-of-range, or string "1" | AX402 |
| H02 | missing/duplicate/extra parameter or nested evidence field | AX402 |
| H03 | known evidence without reference, wrong scalar type, extra fields or null | AX402 |
| H04 | unknown evidence with value or unrecognized reason | AX402 |
| H05 | malformed UTF-8 or trailing JSON document | AX402 |
| R01 | source > 65536 bytes or syntax/whole-AST depth > 64 (including mixed blocks and expressions) | AX601 |
| R02 | >32 active function calls or >10000 evaluation steps | AX602 |
| R03 | host input >65536 bytes or nesting >16 | AX402 |

Add boundary and fuzz cases during implementation. Do not report these expectations as observed outcomes.

## CLI cases

| ID | Scenario | Expected |
|---|---|---|
| C01 | `axiom check examples/withdrawal.ax` | exit 0; stdout is `OK` plus newline |
| C02 | run any valid withdrawal fixture with `--json` | exit 0; one JSON result on stdout; empty stderr |
| C03 | invalid/unchecked-evidence.ax with `check` | AX303; exit 3; empty stdout |
| C04 | invalid-duplicate.json with `run --json` | AX402; exit 2; one diagnostic on stderr; empty stdout |
| C05 | invalid/arithmetic.ax with `run --json` | AX501; exit 4; one diagnostic on stderr; empty stdout |
| C06 | missing path, invalid arguments or unknown decision | AX401; exit 2; empty stdout |
| C07 | oversized source/input, excessive JSON nesting or evaluation work | AX601/AX402/AX602; exit 3/2/4 respectively |
