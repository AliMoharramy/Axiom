# Reference implementation architecture

Status: the Go source frontend and static checker are implemented in internal/source, internal/token, internal/diagnostic, internal/lexer, internal/ast, internal/parser and internal/checker. Evaluation, host input and CLI packages remain planned.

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
| internal/value | Runtime values and evidence tags | Planned |
| internal/eval | Pure evaluation and decision rules | Planned |
| internal/host | Synthetic input decoding and trusted construction | Planned |
| internal/diagnostic | Stable diagnostic records and rendering | Implemented |
| internal/trace | Ordered decision events and serialization | Planned |
| tests/conformance | Language-level positive and negative fixtures | Expectations documented; applicable frontend cases covered by package tests |
| examples | Demonstrations; initially illustrative | Existing examples remain illustrative |

Dependencies flow from CLI to frontend/checker/evaluator, never the reverse. Evaluator accepts only checked programs and validates host inputs again. AST and diagnostics must not depend on external providers. Host adapter is the sole trusted source of known evidence. Use standard library initially; dependencies require rationale.

## Validation

Unit tests per package, grammar/precedence tests, checked arithmetic edge cases, golden diagnostics, evidence refinement and non-forgeability tests, first-match traces, repeatability tests and lexer/parser fuzzing. The checker accepts ASTs, validates structural depth and type/name/control-flow rules, and returns a `CheckedProgram` whose syntax tree is private and only exposed as a defensive copy. Resource limits (source length, nesting and evaluation steps) must be enforced before running untrusted inputs. The frontend guards syntax recursion and expression construction during parsing, then validates the complete AST before returning it. No claims of a hardened sandbox.

## Tooling

Planned commands: axiom check FILE; axiom run FILE --decision NAME --input FILE --json. The module path and Go 1.26.0 minimum are recorded in go.mod. CI is deferred until runtime commands exist and owner confirms budget; local checks remain available.
