# v0.1.0 — Academic Release (draft)

Axiom's first academic milestone delivers a small statically typed, evidence-oriented programming language with an offline interpreter.

## Highlights

- Accepted EBNF, semantics and host/output contract.
- Handwritten lexer and recursive-descent parser with explicit AST and byte spans.
- Exact scalar types, immutable lexical bindings, typed nonrecursive functions and static evidence refinement.
- Deterministic interpreter with checked int64 operations, bounded evaluation and ordered decision traces.
- Offline CLI with check/run, structured diagnostics and documented exit codes.
- Simulated withdrawal decision, five valid fixtures and negative examples.

## Getting started

Install Go 1.26.0 or a compatible later toolchain and follow the [README](../../README.md). Run only synthetic local inputs. See [academic report](report.md), [demo](../../examples/README.md) and [verification gate](verification.md).

## Known limitations

No real payments, model integrations, external effects, recursion, loops or production security guarantees. Known evidence is fixture-asserted. Use ordinary local files; file-size limits do not impose an OS I/O deadline. The JSON decoder's isolated escaped surrogate replacement behavior is documented. Unix instructions are not a native execution receipt. Licensing, public visibility and naming review are deferred. AI assistance is disclosed in the report.

## Release status

The tested A06 candidate passed native Windows/amd64 verification with Go 1.26.0; see the [verification receipt](verification.md) for source identity, actual results and platform limits. Draft only: publish the private release and tag after A06 acceptance and explicit maintainer approval.
