# Roadmap

The academic release is the only active track. Milestones and issues are the execution source of truth; acceptance evidence is required before closing tasks. Foundation PR [#1](https://github.com/AliMoharramy/Axiom/pull/1) is merged.

## v0.1.0 — Academic Release

| Order | Issue | Exit gate |
|---|---|---|
| A01 | [#2 — Specification](https://github.com/AliMoharramy/Axiom/issues/2) | Owner accepts grammar, semantics, contracts and conformance expectations |
| A02 | [#3 — Frontend](https://github.com/AliMoharramy/Axiom/issues/3) | Go module, lexer, parser, AST, source spans and negative tests |
| A03 | [#4 — Static checker](https://github.com/AliMoharramy/Axiom/issues/4) | Typing, lexical scope, evidence refinement and call graph tests |
| A04 | [#5 — Interpreter](https://github.com/AliMoharramy/Axiom/issues/5) | Bounded deterministic execution and decision traces |
| A05 | [#6 — CLI and demo](https://github.com/AliMoharramy/Axiom/issues/6) | Reproducible offline fintech demo and CLI conformance |
| A06 | [#7 — Release](https://github.com/AliMoharramy/Axiom/issues/7) | Actual verification receipts, academic report, defense walkthrough and owner-approved tag |

One focused PR at a time; no later task before the preceding acceptance gate. Prefer standard-library Go and local checks; no paid services or new infrastructure. No deadline is assumed. The reference language is intentionally small: loops, recursion, live AI, external effects and real money are not academic blockers.

## After academic submission

| Milestone | Issues |
|---|---|
| v0.2.0 — Trusted Execution & Fintech | [#8](https://github.com/AliMoharramy/Axiom/issues/8) effects/approvals; [#9](https://github.com/AliMoharramy/Axiom/issues/9) finance/receipts |
| v0.3.0 — AI-Native & Portfolio Release | [#10](https://github.com/AliMoharramy/Axiom/issues/10) AI/MCP; [#11](https://github.com/AliMoharramy/Axiom/issues/11) developer tooling and public-release review |

v0.4 agent workflows and v1.0 ecosystem are aspirational, not scheduled. Public visibility, license and naming are owner decisions.
