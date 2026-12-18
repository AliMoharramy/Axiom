# Axiom

**A programming language for trusted intelligence.**

Axiom is an early-stage language design and research project for human developers and AI systems. It explores evidence-oriented programming: making the provenance and validity of information, uncertainty, decisions and authority explicit before an external action is allowed.

Its first practical application is a simulated fintech decision engine. The language core is domain-neutral; finance is a proving ground, not a restriction.

> Status: v0.1.0 academic milestone accepted by the maintainer; the source frontend, static checker, deterministic runtime and offline CLI are implemented. There is no production security guarantee or live financial integration.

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

This program can be checked and run with the v0.1 CLI against explicitly selected synthetic fixture JSON. All examples are simulated; an allow result is data and does not authorize or execute a withdrawal.

## Project documents

- [Vision and manifesto](docs/manifesto.md)
- [Language design and v0.1 scope](docs/language/design.md)
- [Semantic model](docs/language/semantics.md)
- [Language grammar](docs/language/grammar.ebnf)
- [Architecture](docs/architecture.md)
- [Trust and threat model](docs/security/threat-model.md)
- [Fintech demonstration](docs/use-cases/fintech.md)
- [Research and evaluation](docs/research.md)
- [Academic report](docs/academic/report.md) · [Persian defense guide](docs/academic/defense-fa.md)
- [Release verification](docs/academic/verification.md) · [Release notes](docs/academic/release-notes.md)
- [Roadmap](ROADMAP.md)
- [Decision records](docs/adr/README.md)
- [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)

## Development

The reference implementation uses Go 1.26.0 and the standard library. The CLI preserves the source → parser → checker → host decoder → evaluator pipeline. It bounds source and input reads, uses strict synthetic JSON fixtures, and returns decision data without external effects.

### Windows PowerShell

```powershell
New-Item -ItemType Directory -Force .\bin | Out-Null
go build -o .\bin\axiom.exe .\cmd\axiom
.\bin\axiom.exe check .\examples\withdrawal.ax
.\bin\axiom.exe run .\examples\withdrawal.ax --decision withdrawal --input .\examples\fixtures\D04-allow.json --json
go test -count=1 ./...
```

Run all five simulated withdrawal fixtures:

```powershell
Get-ChildItem .\examples\fixtures\D*.json | Sort-Object Name | ForEach-Object {
    & .\bin\axiom.exe run .\examples\withdrawal.ax --decision withdrawal --input $_.FullName --json
    if ($LASTEXITCODE -ne 0) { throw "Axiom demo failed for $($_.Name)" }
}
```

### Unix shell

```sh
mkdir -p ./bin
go build -o ./bin/axiom ./cmd/axiom
./bin/axiom check ./examples/withdrawal.ax
./bin/axiom run ./examples/withdrawal.ax --decision withdrawal --input ./examples/fixtures/D04-allow.json --json
go test -count=1 ./...
```

Run all five simulated withdrawal fixtures:

```sh
set -eu
for input in examples/fixtures/D*.json; do
    ./bin/axiom run ./examples/withdrawal.ax --decision withdrawal --input "$input" --json
done
```

Axiom is intended for eventual open-source publication. Repository visibility and licensing remain owner-controlled; no open-source license has been granted yet.
