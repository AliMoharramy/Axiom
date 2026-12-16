# First use case: simulated withdrawal decision

## Goal

Demonstrate the difference between AI proposals, evidence-sensitive decisions and actual authorization. A simulated withdrawal is the first reference scenario; the core language is not finance-specific.

Inputs: amount in integer minor units and identity evidence. All data is fictional. An amount of 1000 means 10.00 in a currency with two minor digits; no currency conversion is involved.

| Scenario | Expected decision |
|---|---|
| Unknown identity, any amount | review |
| Known false identity | deny |
| Known true identity, nonpositive amount | deny |
| Known true identity, positive amount | allow |

Rule ordering is deliberate: the identity gate precedes amount checking. An allow outcome means only the demo's limited decision conditions are satisfied; it does not check balance, sanctions, risk, actual authority or payment execution.

See [illustrative source](../../examples/withdrawal.ax). Future versions may add typed Money, checked decimal operations, verified balances, risk policies, capability-scoped payment actions and human approval. External state changes, concurrency and settlement require real infrastructure guarantees outside the core language.

## Demonstration acceptance

Show source, tokens/AST in debugging output if available, checker diagnostics for invalid evidence access, four outcomes, JSON traces, and deterministic replay of identical synthetic inputs. Compare the explicit unknown behavior against a simple baseline conditional. No real payment provider or account is used.
