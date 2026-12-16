# Reference implementation architecture

Status: planned; no packages implemented.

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

## Planned Go package layout

| Path | Responsibility |
|---|---|
| cmd/axiom | CLI entry point, input/output and exit status |
| internal/source | Source files, byte spans, line mapping |
| internal/token | Token kinds and locations |
| internal/lexer | UTF-8 scanning and lexical diagnostics |
| internal/ast | Typed node definitions and source spans |
| internal/parser | Recursive descent and Pratt expression parsing |
| internal/checker | Name resolution, typing, evidence refinement, call graph |
| internal/value | Runtime values and evidence tags |
| internal/eval | Pure evaluation and decision rules |
| internal/host | Synthetic input decoding and trusted construction |
| internal/diagnostic | Stable diagnostic records and rendering |
| internal/trace | Ordered decision events and serialization |
| tests/conformance | Language-level positive and negative fixtures |
| examples | Demonstrations; initially illustrative |

Dependencies flow from CLI to frontend/checker/evaluator, never the reverse. Evaluator accepts only checked programs and validates host inputs again. AST and diagnostics must not depend on external providers. Host adapter is the sole trusted source of known evidence. Use standard library initially; dependencies require rationale.

## Validation

Unit tests per package, grammar/precedence tests, checked arithmetic edge cases, golden diagnostics, evidence refinement and non-forgeability tests, first-match traces, repeatability tests and lexer/parser fuzzing. Resource limits (source length, nesting and evaluation steps) must be enforced before running untrusted inputs. No claims of a hardened sandbox.

## Tooling

Planned commands: axiom check FILE; axiom run FILE --decision NAME --input FILE --json. Toolchain version and module path are selected at implementation kickoff. CI is deferred until runtime commands exist and owner confirms budget; local checks must remain available.
