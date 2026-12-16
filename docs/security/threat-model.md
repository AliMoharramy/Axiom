# Trust and threat model

Status: design candidate; no production sandbox or live financial guarantees.

## Boundary

Source code and AI outputs are untrusted. The interpreter, its configuration and deliberately selected synthetic fixtures form the demo trust boundary. The fixture loader validates structure and types, not authenticity. A user controlling the fixture can assert Known; this is expected in a simulation. The language itself cannot mint Known evidence or bypass static evidence access checks. Future adapters must independently authenticate real evidence.

| Threat | Required mitigation/test |
|---|---|
| Source-level evidence forgery | No constructors or unchecked .value; negative tests |
| Host input confusion | Reject malformed/duplicate/unknown fields and wrong types |
| Unknown treated as false/true | Explicit tags and refinement tests |
| Arithmetic/type failures | Static checks, checked arithmetic and runtime guards |
| External action | No effect syntax or adapters in v0.1 |
| Resource exhaustion | Enforce specification bounds and fuzz frontend |
| Misleading trace | Only evaluated rules, deterministic order and golden fixtures |
| Sensitive data leakage | No raw inputs in diagnostic/trace; no secrets in programs/fixtures |
| Prompt injection | Treat model/tool text as data; future adapters cannot grant authority |
| Approval replay, races, duplicate actions | Future action-bound approvals, current-state checks, durable idempotency and reconciliation |

allow is a decision result, not a real authorization. No network, actual payments or claims of compliance. See [contract](../language/contract.md) for precise bounds.
