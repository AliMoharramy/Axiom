# Axiom v0.1 — Design and implementation report

Course: Design of Programming Languages · Computer Engineering

Status: A06 verification completed on the tested candidate; technical review and maintainer approval recorded on 2026-12-18.

## Abstract

Axiom is a small, statically typed interpreted language designed to express evidence-sensitive, explainable decisions. It distinguishes missing evidence from known false values, requires a conservative static refinement before reading evidence payloads, and evaluates ordered decision rules with explicit reasons. The reference implementation is written in Go using only its standard library. The academic prototype demonstrates simulated financial withdrawal decisions without external actions, actual payments or model calls.

## 1. Motivation and design objectives

Conventional programs can represent uncertainty and produce logs, but those conventions must be designed and enforced by each application. Axiom makes evidence tags, restricted evidence access, ordered decisions and structured traces part of a language contract. Its longer-term motivation is to separate AI proposals from validation and execution authority. v0.1 implements the validation and decision layer only.

Objectives: a precise grammar; readable syntax; exact static typing; explicit uncertainty; deterministic evaluation; bounded execution; reproducible positive and negative examples. This is a domain-neutral language prototype with a finance demonstration, not a financial authorization system.

## 2. Related work

[Rego](https://www.openpolicyagent.org/docs/policy-language) is a declarative policy language with undefined results and configurable strict treatment of built-in errors. [Cedar](https://docs.cedarpolicy.com/auth/authorization.html) expresses authorization policies, including forbid-overrides-permit. Axiom uses ordered first-match decisions, typed Known/Unknown inputs and explicit errors; it does not grant authorization. These are design differences, not evidence of research novelty or superiority. See [research plan](../research.md).

## 3. Syntax and semantics

The normative [EBNF](../language/grammar.ebnf), [semantics](../language/semantics.md) and [input/output contract](../language/contract.md) define v0.1. A program contains one or more function or decision declarations. The types are Int (checked signed 64-bit), Bool, Text, Unit and Evidence of a scalar. Bindings are immutable; functions are typed and nonrecursive; if/else introduces lexical child scopes. Operators have fixed precedence and no implicit conversions.

Excerpt of the grammar (see full EBNF for definitions):

```ebnf
program = declaration, { declaration }, EOF ;
decision = "decision", identifier, "(", [ parameters ], ")", "{", { rule }, fallback, "}" ;
rule = "when", expression, "{", outcome, "}" ;
fallback = "otherwise", "{", outcome, "}" ;
outcome = ("allow" | "deny" | "review"), "because", string, ";" ;
```

Known(v, source, reference) carries a scalar and fixture metadata; Unknown(reason) carries no scalar. Source programs cannot construct the tags. A guard of the exact form identifier is unknown, optionally parenthesized, establishes a known-state fact on its false path. Facts are attached to lexical binding identity rather than variable names. They do not propagate through aliases, calls, compound predicates or newly gained facts past an if join. The evaluator defensively checks the tag again.

## 4. Implementation

| Component | Method |
|---|---|
| Source/lexer | Byte offsets, UTF-8 validation, longest-match tokens, decoded literals and bounded input |
| Parser | Handwritten recursive descent with precedence layers; full input consumption; mandatory fallback; syntax and whole-AST bounds |
| AST | Explicit syntax nodes retaining source spans |
| Checker | Global signatures, lexical bindings, structural type equality, conservative evidence refinement, definite returns and acyclic call graph |
| Host | Typed synthetic JSON; duplicate-key rejection, precise int64 decoding and field validation |
| Interpreter | Tree walking of sealed checked syntax; lexical environments, checked arithmetic and short circuit |
| Trace/CLI | First-match decision events, stable diagnostics, check/run commands and exit codes |

See [architecture](../architecture.md). For example, inside a function the expression 10 + 20 * 3 becomes a Plus node whose right child is a Multiply node; evaluation yields 70. This is a conceptual illustration of precedence, not an AST-dump CLI feature.

The checker rejects unchecked access such as return e.value for an Evidence<Bool> parameter without refinement (AX303). At runtime, unknown evidence remains distinct from known false. Decision evaluation stops after the first true guard; otherwise is mandatory.

## 5. Evaluation method and observed results

The expected [conformance cases](../../tests/conformance/README.md) were specified before evaluation. The [demo](../../examples/README.md) records the historical A05 execution on a built Windows CLI, Go 1.26.0, tested head 320718286e5072c2ec8ab37a08857277c9a59ccb (merged tree at ae3a9532e21c875e5a12d2f302bfe6adcf06411d).

| Case | Expected and reported outcome | Trace events | Exit |
|---|---|---:|---:|
| D01 missing identity | review | 1 | 0 |
| D02 known false | deny | 2 | 0 |
| D03 zero amount | deny | 3 | 0 |
| D04 known true, positive amount | allow | 4 | 0 |
| D05 missing identity, negative amount | review | 1 | 0 |

All five A05 reported outputs matched expected decoded JSON. The A06 candidate was verified by Codex on the maintainer’s Windows workstation at source commit `f80e70ec2f812077ad457350694474d0755333cf` with Go 1.26.0 on Windows/amd64. Its built CLI reproduced all five decoded expected JSON results, trace order, exit codes and stream separation; a repeated D04 output was byte-identical. Full commands, artifact identity and diagnostics are recorded in [verification.md](verification.md).

A conventional Go conditional baseline is provided in [baseline_test.go](../../examples/baseline/baseline_test.go). The command `go test -count=1 -v ./examples/baseline` passed all five cases on the A06 candidate. In each case, the ordinary Go result, Axiom result and expected decision matched:

| Case | Expected | Conventional Go | Axiom | Axiom trace events |
|---|---|---|---|---:|
| D01 missing identity | review | review | review | 1 |
| D02 known false | deny | deny | deny | 2 |
| D03 zero amount | deny | deny | deny | 3 |
| D04 known true, positive amount | allow | allow | allow | 4 |
| D05 missing identity, negative amount | review | review | review | 1 |

Ordinary Go can express the same policy; the comparison illustrates language-level enforcement and automatic trace generation rather than performance or safety superiority. The baseline intentionally does not implement a general JSON validator, language checker or trace engine.

## 6. Limitations and future work

This is an offline prototype with no live AI integration, network, authorization or financial transaction execution. Known values are synthetic assertions, not authentication. No real balance, risk or compliance checks exist in the demo. No loops, recursion, mutation, decimal currency type, effects, VM or IDE extension. The checker expects parser-produced source syntax; arbitrary external ASTs are not supported. Go JSON decoding can replace isolated escaped UTF-16 surrogates. Bounded file reads control allocation, not wall-clock blocking on special files; use ordinary local files. The limits are safeguards rather than a hardened sandbox. Windows execution is evidenced; Unix commands are documented but must not be described as tested without a receipt. Fuzz runs are bounded smoke checks.

Future work: capability-scoped effects, action-bound approvals, financial value types and reconciliation, model-independent adapters and developer tools. No such features are claimed as implemented.

## 7. Conclusion

Axiom demonstrates a complete small-language pipeline with explicit evidence tags, static validation and explainable deterministic decisions. The prototype supports an academically reproducible case study while reserving trusted external execution for later design and validation.

## Assistance and evidence

AI tools (ChatGPT and Codex) assisted with design, implementation, review and documentation. The student must review this disclosure against course rules and understand and be able to explain the code. No independent execution by the review assistant is asserted. Final A06 evidence is tracked in [verification.md](verification.md); release publication and the exact tag target are recorded in [Issue #7](https://github.com/AliMoharramy/Axiom/issues/7).
