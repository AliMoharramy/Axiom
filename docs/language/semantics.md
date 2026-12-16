# Axiom v0.1 semantics

Status: normative candidate pending A01 acceptance. MUST describes expected behavior, not an implemented guarantee. See [grammar](grammar.ebnf) and [host contract](contract.md).

## Lexical rules

Source is valid UTF-8 without BOM. Identifiers are case-sensitive ASCII as in EBNF. All word terminals are reserved. Whitespace is space, tab, CR or LF; // comments end at LF or EOF. Use longest operator match. Strings use double quotes and only escapes for quote, backslash, n, r, t. Reject raw control characters U+0000–U+001F, invalid escapes and unterminated strings. Text is decoded UTF-8, no normalization. Integers are base 10, leading zeros allowed. An unsigned integer literal must be <= 9223372036854775807; MIN_INT is expressible as -9223372036854775807 - 1. Reject out-of-range literals before execution.

## Types and operators

| Operation | Operand types | Result |
|---|---|---|
| + - * /; unary - | Int | Int |
| < <= > >= | Int, Int | Bool |
| == != | identical Int, Bool or Text | Bool |
| ! | Bool | Bool |
| &&, \|\| | Bool, Bool | Bool |
| is unknown | Evidence<T> | Bool |
| .value | known-refined evidence identifier | T |

No implicit conversion, truthiness, string concatenation or equality of Evidence/Unit. Arithmetic is signed checked int64; division truncates toward zero, division by zero and MIN_INT/-1 fail. Binary operands and arguments evaluate left-to-right; && and || short circuit. Arithmetic and logical chains associate left; unary operators associate right; comparison and equality are non-chainable without parentheses. Precedence follows EBNF. Unit is a single value; bare return returns Unit. No ambient time, randomness, I/O or effects.

## Bindings and functions

A single global namespace contains function and decision names; duplicates are errors. Forward function references are legal; no function/decision overloading or first-class functions. Parameter names are unique in their scope and must not be Unit. Decision parameters are scalar or Evidence<scalar>. Function bodies share the parameter scope; nested blocks create lexical child scopes. A let initializer resolves in the existing environment before insertion. Duplicate bindings in the same scope are rejected; nested shadowing is legal. An annotation must match the initializer type exactly; otherwise infer that exact type. Local names are separate from global function names; call syntax resolves only global functions. Functions cannot invoke decisions; decision guards may invoke functions. All function call cycles, even unreachable, are rejected.

Return is valid only inside functions. Every path MUST explicitly return the declared type; bare return is only for Unit, and return expression must match exactly. For definite return, a return statement terminates; an if terminates only when both branches terminate. A block terminates when a reachable statement terminates; reject unreachable statements after that. No implicit fallthrough. if guards and decision guards must be Bool. Analyze all statements, including both branches, regardless of constant guards.

## Evidence

Evidence<T> is Known(value:T, source:Text, reference:Text) or Unknown(reason:Text). Source programs cannot construct either tag or convert T to Evidence<T>; host parameters are the origin of evidence. A program may pass or bind existing evidence unchanged. Known means fixture-asserted in this prototype, not proof of truth. No interprocedural propagation of known-state facts.

Only an exact guard of the form identifier is unknown, with optional enclosing parentheses, creates a refinement. It marks that resolved binding known in the else block and after a false decision guard; then/true branch receives no known fact for that binding. Preserve incoming facts in nested scopes by binding identity, not spelling. Do not propagate newly gained facts past an if join, through aliases, &&/||, negation, or function calls. A .value access requires an in-scope known fact; even if runtime data happens to be known, unchecked access is a static error. Runtime additionally checks the tag defensively. A known false scalar differs from Unknown. Unknown reason codes are in the host contract.

## Decisions and errors

A named decision receives typed host parameters. Evaluate when guards in source order; first true guard selects its terminal outcome. If all false, select mandatory otherwise. Each reason must contain at least one non-whitespace character after decoding. False guards record only index and false; selected guards record true, outcome and reason. Fallback records its index and outcome/reason without a guard. No skipped rules are logged. Any lexical, syntax, static, host or runtime error aborts; no successful decision or partial trace is returned. Failures are not deny decisions. allow never grants authority or performs an action.

## Bounds

Enforce all limits in [contract](contract.md). An acyclic call graph alone does not bound work cheaply: a function may call another repeatedly. Evaluation budget is mandatory. Determinism is defined by the exact source, typed inputs, spec/runtime version and fixed limits; no timestamps in logical results.
