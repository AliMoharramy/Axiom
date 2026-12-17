# v0.1 host, CLI and output contract

Status: accepted A01 normative specification.

## CLI

- axiom check FILE validates the entire program, including declarations not executed. Success prints "OK" plus newline; exit 0.
- axiom run FILE --decision NAME --input FILE --json checks the entire program, resolves the named decision, validates inputs and evaluates it. JSON success is written to stdout; all three outcomes exit 0.
- Without --json, print outcome and reason as a readable line and retain exit semantics. No interactive input, network, or program-controlled file access.
- Exit 2 = usage, file/input or unknown-decision error; 3 = lex/parse/type/compile limit; 4 = runtime error or runtime limit. Errors produce no stdout. With --json, stderr is one diagnostic JSON object followed by newline; otherwise render code and message (and source position when present).

## Host JSON

A UTF-8 JSON object maps each decision parameter name to one value. Reject duplicate keys at every level, trailing documents, extra/missing keys, nulls, invalid UTF-8 and wrong types. Int is a JSON integer token with no fraction or exponent, in int64 range; never decode through float64. Bool is JSON true/false; Text is a JSON string. Evidence is exactly one of:

```json
{"state":"known","value":true,"source":"demo-fixture","reference":"identity-001"}
```

```json
{"state":"unknown","reason":"missing"}
```

Known.value must match the declared scalar type. source/reference must be nonempty after trimming whitespace; allowed unknown reasons: missing, rejected, unavailable. No unexpected fields. Input fixtures are explicitly selected synthetic assertions, not authentication. Never accept arbitrary model/user JSON as verified real-world evidence.

## Logical result

```json
{
  "spec_version": "0.1",
  "decision": "withdrawal",
  "outcome": "allow",
  "reason": "Decision requirements satisfied",
  "trace": [
    {"rule": 1, "matched": false},
    {"rule": 2, "matched": false},
    {"rule": 3, "matched": false},
    {"rule": 4, "outcome": "allow", "reason": "Decision requirements satisfied"}
  ]
}
```

Rules are 1-based; fallback index is number of when rules + 1 and omits matched. For a selected when, include matched:true, outcome and reason. No extra fields, raw inputs, evidence references, timings or secrets. Reason literals are program-authored; authors must not embed confidential values. JSON field order/whitespace are not semantic; compare decoded objects, preserving trace order.

## Diagnostics

One deterministic first error (lex then parse then static then input then evaluation for well-formed CLI arguments/files). Format: {"code":"AX301","message":"type mismatch","span":{"start":0,"end":1,"line":1,"column":1}}. Span is half-open byte offsets, 1-based line and byte column; LF increments line; EOF may have zero width. span is null for CLI/input errors not associated with source. Messages are human-readable, not stable for automated matching. Never echo raw input or secrets. Codes are stable in v0.1:

| Code | Meaning |
|---|---|
| AX101 | Lexical error / literal out of range |
| AX201 | Syntax error |
| AX301 | Type mismatch / invalid operation / return type |
| AX302 | Name resolution / duplicate binding |
| AX303 | Unchecked evidence access |
| AX304 | Recursive call cycle / missing return / unreachable statement |
| AX305 | Empty decision reason |
| AX401 | Invalid CLI usage / file / unknown decision |
| AX402 | Invalid host JSON or value |
| AX501 | Arithmetic failure |
| AX502 | Defensive runtime invariant violation |
| AX601 | Frontend or static resource limit (exit 3) |
| AX602 | Evaluation resource limit (exit 4) |

A missing fallback is AX201. Implementations may choose the first error within a phase deterministically; conformance fixtures isolate errors.

## Fixed limits

| Resource | Inclusive maximum |
|---|---:|
| Source or host input file | 65536 bytes each |
| Tokens excluding EOF | 16384 |
| Syntax/AST nesting depth | 64 |
| Declarations | 128 |
| Parameters per declaration | 32 |
| Decoded Text, reasons and evidence metadata | 4096 UTF-8 bytes each |
| Host JSON nesting | 16 |
| Active function calls | 32 |
| Evaluation steps | 10000 |

Reject excessive source/text literals during frontend validation; excessive host text/input during host validation. Count one evaluation step per entered expression, statement, decision rule (including fallback) and function call entry, in addition to the nodes evaluated within each; abort before step 10001. Check nesting during parsing and AST validation, not only after recursion. The AST limit counts structural nodes along each root-to-leaf path, with Program at depth 1; depth 64 is accepted and depth 65 is rejected. Include declarations, blocks, statements, rules, outcomes, type/parameter nodes and expression nodes (including groups). This conservative counting convention also bounds mixed block/expression nesting. The independent syntax-recursion guard remains in force. Host oversized/invalid inputs use AX402 (unreadable file AX401). These are prototype safeguards, not hardened sandbox guarantees.
