# Roadmap

All milestones below are planned, not shipped. Completion requires recorded acceptance evidence.

| Stage | Deliverable | Exit gate |
|---|---|---|
| F0 Foundation | Vision, scope, architecture, ADRs, threat model | Owner reviews design and open decisions |
| F1 Specification | Freeze v0.1 grammar, typing, evidence refinement, diagnostics, input/result contract | Positive and negative conformance fixtures agreed |
| F2 Frontend | Go module, source spans, lexer, parser, AST | Token/precedence/error tests and fuzz seeds pass |
| F3 Static semantics | Name resolution, typing, call graph, evidence guards | Negative tests reject invalid and forged evidence |
| F4 Runtime | Checked evaluator, synthetic input, decisions and trace | Deterministic golden cases and resource-limit tests pass |
| F5 Delivery | CLI, example, reproducible checks and academic report | Clean build, test evidence, live demo and limitations documented |

## Beyond v0.1

- v0.2: explicit effects, capability checks, approvals, receipts and simulated action adapters.
- v0.3: provider-neutral AI adapters, machine-readable AST and diagnostics, MCP integration.
- v0.4: bounded agent workflows, budgets and recovery.
- v1.0: stable specification, SDK and ecosystem tooling; release only after compatibility and security review.

No calendar commitments until the academic deadline and available capacity are known. Prioritize a correct small language over speculative features.
