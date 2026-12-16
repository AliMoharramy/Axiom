# Trust and threat model

Status: draft. The v0.1 prototype is offline and not a production sandbox.

## Assets and boundaries

Protect integrity of source, checked AST, evidence metadata, decision output and diagnostics. Treat source code, AI output, documents and user-provided JSON as untrusted. Trust the interpreter, its configuration and explicitly selected host fixtures. Synthetic fixtures are not real identity attestations. No real credentials or transactions may enter examples or tests.

| Threat | Proposed mitigation / required test |
|---|---|
| Evidence forgery | No language-level Known constructor; strict host fixture validation; negative tests |
| Missing evidence treated as false or true | Explicit unknown variant and exhaustive behavior tests |
| Type confusion / overflow | Static checker plus defensive runtime checks |
| Unauthorized effect | No external effect syntax or adapters in v0.1 |
| Resource exhaustion | Source, depth, call and evaluation-step limits; fuzz tests |
| Misleading trace | Emit events only for evaluated rules; stable ordering; golden tests |
| Sensitive data leakage | Redact inputs by default; no raw secrets in fixtures |
| Prompt injection | Treat model/tool text as data; future adapters cannot grant capabilities |
| Approval replay / state races | Future action tokens bound to operation, actor, freshness and state; atomic checks at effect boundary |
| Duplicate external action | Future durable idempotency and reconciliation; no claim of exactly-once execution |

## Release boundaries

No live financial integration, network calls, real approval system or claims of compliance. A decision of allow is not proof that an external operation is safe or authorized. Security-sensitive changes require negative tests and explicit review. Future effects require a separate threat-model revision.
