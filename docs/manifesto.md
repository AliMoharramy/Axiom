# Language manifesto

Status: project direction; mechanisms remain draft until validated.

## Mission

Make the path from information to decision to authorized action explicit, inspectable and testable for both humans and AI systems.

## Principles

1. Evidence over assertion: a claim of validity is not proof; a trusted verifier must establish what a value means.
2. Explicit uncertainty: missing, rejected and verified information are distinguishable; unknown is not false.
3. Deterministic core: the same program, inputs and configuration produce the same pure result and logical trace.
4. Explainability by construction: record evaluated rules and reasons, not private model reasoning or invented rationales.
5. Authority is separate from knowledge: a valid decision is not permission to act.
6. Deny by default at external effect boundaries; unsupported operations fail closed.
7. Human oversight: approvals bind to a specific action and context, not a blanket grant.
8. Machine-readable semantics and diagnostics: code should be analyzable and repairable by tools.
9. Model independence: AI and external tools are adapters, not trusted primitives.
10. Small, composable core: finance, security and workflow concerns extend rather than redefine it.

## Non-goals

Replacing general-purpose languages, building an LLM, guaranteeing factual truth from provenance alone, reproducing model chain of thought, claiming formal verification without proof, or operating real financial infrastructure in the academic prototype.

## Design question

Can a compact language make evidence-sensitive decisions easier to validate, explain and safely integrate than conventional application code? Novelty and usability are hypotheses to evaluate, not established results.
