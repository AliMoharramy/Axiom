# Research and evaluation plan

Status: initial research agenda; not a completed literature review.

## Questions

- Can evidence tags and static refinement prevent accidental use of unknown values?
- Does structured decision output improve inspection versus ordinary conditional logic?
- Can the pure core remain deterministic when future model interactions are separated into effects?
- Can AI-generated code be validated using structured diagnostics and a small grammar?

## Related work to review

Primary starting points (not yet a systematic comparison): [Rego / Open Policy Agent](https://www.openpolicyagent.org/docs/), [Cedar](https://www.cedarpolicy.com/), [LMQL](https://lmql.ai/), [Koka](https://koka-lang.github.io/koka/doc/index.html), [Datalog](https://en.wikipedia.org/wiki/Datalog), and [MCP specification](https://modelcontextprotocol.io/specification/). Review refinement types, information-flow control, provenance, effect systems, capability security and three-valued logic. Record exact editions and access dates in the eventual bibliography.

## Evaluation protocol

Create identical synthetic scenarios for a conventional Go baseline and Axiom. Document expected decisions before implementation. Measure correctness, rejected invalid programs, determinism, trace completeness, code size and diagnostic usefulness. A future AI generation experiment must record model/version, prompts, sample size, validation criteria and limitations; no claims of token savings or superior correctness before measurement.

## Academic deliverables

Problem statement, related work, grammar, type and evaluation rules, architecture, reference implementation, test evidence, reproducible demo, limitations and future work. Distinguish design claims from measured results. Record AI assistance according to course policy.
