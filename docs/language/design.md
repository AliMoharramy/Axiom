# Axiom language design — v0.1

Status: A01 specification candidate, pending maintainer acceptance. The normative candidate consists of [grammar](grammar.ebnf), [semantics](semantics.md) and [host/CLI contract](contract.md). This overview does not override them.

Axiom is a small statically typed interpreted language with evidence-sensitive decisions. Evidence-oriented programming is its proposed design philosophy, not an established paradigm or demonstrated research novelty.

## Academic scope

- Int (signed 64-bit), Bool, Text, Unit and Evidence<T> for scalar T.
- Immutable local bindings, lexical scope, typed functions, if/else, arithmetic, comparison and logical expressions.
- Known/Unknown evidence tags and explicit safe value access.
- Ordered decision guards, mandatory fallback and allow/deny/review outcomes with reasons.
- Deterministic evaluator, bounded execution, structured diagnostics, CLI check/run and synthetic fintech examples.

The language is offline and has no external effects. Decisions are data, not authorization. Axiom source cannot mint evidence; an explicitly selected synthetic fixture can assert Known values, but these are not independently authenticated. A future trusted adapter must establish authenticity outside the language.

## Deferred

Loops, recursion, mutation, records, user-defined generics, exceptions, real AI/model calls, MCP, effects, capabilities, approvals, decimal/money, REPL and bytecode. The .ax extension is used for v0.1. Name, license and public distribution remain open for the post-academic review.

See [conformance expectations](../../tests/conformance/README.md) and [roadmap](../../ROADMAP.md).
