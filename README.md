# Axiom

**A programming language for trusted intelligence.**

Axiom is an early-stage language design and research project for human developers and AI systems. It explores evidence-oriented programming: making the provenance and validity of information, uncertainty, decisions and authority explicit before an external action is allowed.

Its first practical application is a simulated fintech decision engine. The language core is domain-neutral; finance is a proving ground, not a restriction.

> Status: v0.1 specification accepted; the source frontend, static checker and deterministic library runtime are implemented. There is no CLI, production security guarantee or live financial integration.

## Why Axiom?

AI-generated proposals are not inherently trustworthy or authorized. Axiom aims to separate probabilistic proposals from deterministic validation and controlled execution. It prioritizes inspectable decision records, explicit unknowns and machine-readable diagnostics without depending on any particular model provider.

## Illustrative syntax

```axiom
decision withdrawal(amount: Int, identity: Evidence<Bool>) {
    when identity is unknown {
        review because "Identity evidence missing";
    }
    when identity.value == false {
        deny because "Identity verification failed";
    }
    when amount <= 0 {
        deny because "Invalid amount";
    }
    otherwise {
        allow because "Decision requirements satisfied";
    }
}
```

This is a design sketch, not executable code. An allow decision does not itself authorize or execute a withdrawal.

## Project documents

- [Vision and manifesto](docs/manifesto.md)
- [Language design and v0.1 scope](docs/language/design.md)
- [Semantic model](docs/language/semantics.md)
- [Language grammar](docs/language/grammar.ebnf)
- [Architecture](docs/architecture.md)
- [Trust and threat model](docs/security/threat-model.md)
- [Fintech demonstration](docs/use-cases/fintech.md)
- [Research and evaluation](docs/research.md)
- [Roadmap](ROADMAP.md)
- [Decision records](docs/adr/README.md)
- [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)

## Development

The reference implementation uses Go and the standard library. The source frontend provides source spans, diagnostics, a lexer, AST and parser; the static checker validates types, scopes, evidence refinements and function control flow; the deterministic library runtime evaluates sealed checked programs with strict synthetic JSON inputs and bounded execution. Run go test ./..., go vet ./... and go build ./... for local checks. CLI execution remains planned for A05.

Axiom is intended for eventual open-source publication. Repository visibility and licensing remain owner-controlled; no open-source license has been granted yet.
