# Contributing to Axiom

Axiom is in design phase. Start with a GitHub issue for substantive proposals and use a focused pull request. Discuss syntax and semantic changes before implementation. The maintainer owns release and specification decisions.

## Workflow

1. Identify the issue, scope and acceptance criteria.
2. Branch from main; use descriptive commits (docs:, feat:, fix:, test:, refactor:).
3. Update specification and examples with any behavior change.
4. Add positive and negative tests once tooling exists.
5. Report exact commands and observed results; distinguish skipped or unavailable checks.
6. Request review and merge only after acceptance.

No unrelated refactors, live financial data, credentials, generated binaries or unreviewed dependencies. Prefer small reversible changes. AI-generated code is subject to the same review and evidence requirements as human-authored code; follow academic disclosure requirements.

## Definition of done

Acceptance criteria met, relevant tests pass, docs consistent, no hidden scope expansion, known limitations disclosed. Design-only PRs validate document consistency rather than claiming runtime tests.
