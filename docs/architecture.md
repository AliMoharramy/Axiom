# Reference implementation architecture

Status: the Go source frontend, static checker, deterministic library runtime and offline CLI are implemented.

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
| cmd/axiom | `check` and `run` commands, bounded file reads, output formatting and exit status mapping | Implemented |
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
| tests/conformance | Language-level positive and negative expectations | D01–D05, runtime limits, host errors and CLI exit/output behavior are exercised by package tests |
| examples | Demonstrations | `examples/withdrawal.ax` is evaluated through parser, checker, host decoder and evaluator tests |

Dependencies flow from CLI to frontend/checker/evaluator, never the reverse. Evaluator accepts only checked programs and validates host inputs again. AST and diagnostics must not depend on external providers. Host adapter is the sole trusted source of known evidence. Use standard library initially; dependencies require rationale.

## Validation

Package tests cover grammar/precedence, checked arithmetic, evidence refinement, host JSON, first-match traces, repeatability and bounded execution. End-to-end tests build and execute the CLI binary against the five synthetic withdrawal fixtures and negative examples, checking exit codes and stdout/stderr separation. The checker returns a `CheckedProgram` with private syntax and a defensive accessor copy; the evaluator accepts only this sealed representation, validates typed host values before guards, and enforces 32 active calls and 10000 evaluation steps. The CLI reads no more than one byte above the source/input limit before rejecting oversized data. These are prototype safeguards, not a hardened sandbox.

## Tooling

Commands: `axiom check FILE`; `axiom run FILE --decision NAME --input FILE [--json]`. The module path and Go 1.26.0 minimum are recorded in go.mod. CI remains deferred; local checks are documented in the root README.
