# Language design — v0.1 proposal

Status: draft; not a frozen specification.

Axiom is a small, statically typed, expression-oriented interpreted language with first-class evidence-sensitive decisions. Evidence-oriented programming is its proposed design philosophy, not a claim of a new established paradigm.

## Academic MVP

- Int (signed 64-bit, checked overflow), Bool, Text, Unit.
- Immutable let bindings, lexical scope, arithmetic/comparison/logical expressions, if/else, functions with typed parameters and returns.
- Evidence<T> with known/unknown states and trusted host-origin metadata. A known value is not a universal proof of truth.
- Decision declarations with ordered when rules and mandatory otherwise; outcomes allow, deny, review with nonempty reasons.
- Static type checking, source spans and stable diagnostic codes.
- CLI check and run modes, structured decision output, deterministic trace, examples and tests.
- Synthetic inputs; no network, filesystem writes by programs, model calls, payments or dynamic code execution.

## Evidence boundary

Only the trusted host fixture loader may construct known Evidence<T> in v0.1. Programs may inspect evidence, not promote arbitrary values. Unknown includes a reason code; rejected evidence is represented by unknown with a rejection reason in v0.1 (a separate rejected variant is a future design option). Access to .value requires a proven known state; otherwise the checker rejects it. A known false value remains distinct from unknown.

## Design conventions

Use explicit type annotations on function parameters and returns, case-sensitive identifiers, braces and semicolon-terminated statements. Prefer simple grammar and clear diagnostics over syntactic novelty. No implicit conversions, truthiness, exceptions, mutation, loops, recursion, generics beyond Evidence<T>, or arbitrary user-defined records in the first baseline. Recursion and loops are deferred to keep evaluation bounded; the call graph must be acyclic.

## Future extensions

Effect declarations, capabilities, approvals, action receipts, decimal and typed currencies, workflow recovery, model adapters, MCP, canonical AST interchange, resource budgets and a REPL. These are roadmap items rather than implemented features.

## Open decisions

Finalize the host input format, exact diagnostic schema, Unicode policy beyond ASCII identifiers, source extension (.ax proposed), license, distribution and naming collision review before public release.
