# ADR 0002 — Reference implementation

Status: proposed baseline, 2026-12-16.

Context: the academic project must demonstrate lexical, syntactic and semantic analysis.

Decision: implement in Go using a handwritten lexer, recursive descent for declarations/statements, Pratt parsing for expressions, a static checker and a tree-walking evaluator.

Alternatives: parser generator, transpilation, bytecode VM, native compiler. These can be useful later but add dependencies or distract from the initial learning objectives.

Consequences: direct control over diagnostics and semantics; performance and grammar maintenance trade-offs. Use standard library first, unit and conformance testing, and no paid CI dependency.
