# Semantic model — draft v0.1

The terms MUST and MUST NOT describe intended conformance, not current implementation.

## Evaluation

Expressions evaluate left-to-right. Bool operators short-circuit. Integer arithmetic is checked; division by zero and overflow produce structured errors. No implicit conversion between Bool, Int and Text. Text equality is exact; ordering is restricted to Int. Bindings are immutable; duplicate names in the same scope are rejected. Calls resolve statically; recursive cycles are rejected. A function MUST return a value of its declared type on every path. No access to ambient time, randomness, network or filesystem is available to programs.

## Evidence

Evidence<T> is a tagged value, Known(value, source, reference) or Unknown(reason). Its constructor for Known is host-only. Fixture metadata identifies a simulated source, not a cryptographic attestation. Evidence is not interchangeable with T. The predicate 'e is unknown' yields Bool. Within a branch proved known, e.value yields T; elsewhere it is a static error. In ordered decision rules, falling through an 'e is unknown' rule with a terminal outcome proves e known for subsequent rules. Other refinements are out of scope until specified.

## Decisions

A decision receives typed parameters and evaluates rules in declaration order. The first true guard returns its outcome and reason; later rules are skipped. A mandatory otherwise handles remaining cases. Guard evaluation errors abort the evaluation; they never become allow. Guards MUST be pure Bool expressions. The runtime records the evaluated rule index, boolean result, outcome and reason. Skipped rules are not reported as evaluated. Decision outcome is a data result, not a capability.

## Result contract

Successful evaluation returns a structured record containing spec version, decision name, outcome, reason and ordered trace. Errors return a diagnostic code, message and source span; no allow result is emitted. Determinism is defined over program, typed inputs and interpreter version, excluding host timestamps and transport metadata. Do not log raw confidential values by default.

## Later action model

A proposal must be checked against current state, explicit capabilities, policy and any required approval before an effect can occur. A host adapter must enforce authorization at the actual side-effect boundary, bind approvals to exact operation parameters and freshness, and address races, retries and idempotency. An uncertain effect result is not proof of failure; reconcile before retry. None of these guarantees is provided by v0.1.
