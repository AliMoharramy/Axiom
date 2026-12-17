# Reference implementation architecture

Status: the Go source frontend, static checker and deterministic library runtime are implemented. CLI support remains planned.

```mermaid
flowchart TD
    S[Source] --> L[Lexer]
    L --> P[Parser]
    P --> A[AST]
    A --> C[Static checker]
    C --> E[Tree-walking evaluator]
    H[Trusted synthetic input adapter] --> E
    E --> R[Decision result and logical trace]
    C --> D[Structured diagnostics]
    E --> D
```

## Go package layout

| Path | Responsibility | Status |
|---|---|---|
| cmd/axiom | CLI entry point, input/output and exit status | Planned |
| internal/source | Source files, byte spans, line mapping | Implemented |
| internal/token | Token kinds and locations | Implemented |
| internal/lexer | UTF-8 scanning and lexical diagnostics | Implemented |
| internal/ast | Syntax node definitions and source spans | Implemented |
| internal/parser | Recursive descent with precedence-layered expression parsing | Implemented |
| internal/checker | Name resolution, exact typing, evidence refinement, definite return, recursion checks, and sealed checked-program results | Implemented |
| internal/value | Immutable scalar, Unit and tagged evidence runtime values | Implemented |
| internal/eval | Pure checked-program evaluation, lexical scopes, decision rules and fixed resource budgets | Implemented |
| internal/host | Strict bounded JSON fixture decoding and explicit synthetic evidence construction | Implemented |
| internal/diagnostic | Stable diagnostic records and rendering | Implemented |
| internal/trace | Ordered decision events and logical result serialization | Implemented |
| tests/conformance | Language-level positive and negative expectations | D01–D05, applicable L/H cases and runtime limits are exercised by package tests; CLI cases remain planned |
| examples | Demonstrations | `examples/withdrawal.ax` is evaluated through parser, checker, host decoder and evaluator tests |

Dependencies flow from CLI to frontend/checker/evaluator, never the reverse. Evaluator accepts only checked programs and validates host inputs again. AST and diagnostics must not depend on external providers. Host adapter is the sole trusted source of known evidence. Use standard library initially; dependencies require rationale.

## Validation

Unit tests per package cover grammar/precedence, checked arithmetic, evidence refinement, host JSON, first-match traces, repeatability and bounded execution. The checker accepts ASTs, validates structural depth and type/name/control-flow rules, and returns a `CheckedProgram` whose syntax tree is private and only exposed as a defensive copy. The evaluator accepts only that sealed checked representation, validates typed host values before guards, and enforces 32 active calls and 10000 evaluation steps. Host input rejects duplicate keys, invalid UTF-8, trailing documents and excessive size or nesting. The frontend guards syntax recursion and expression construction during parsing, then validates the complete AST before returning it. These are prototype safeguards, not a hardened sandbox.

## Tooling

Planned commands: axiom check FILE; axiom run FILE --decision NAME --input FILE --json. The module path and Go 1.26.0 minimum are recorded in go.mod. CI is deferred until runtime commands exist and owner confirms budget; local checks remain available.
