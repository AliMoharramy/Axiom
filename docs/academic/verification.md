# A06 release verification gate

Status: pending execution on the A06 candidate. Historical receipts do not substitute for final candidate verification.

Accepted A05 main: ae3a9532e21c875e5a12d2f302bfe6adcf06411d. A05 tested head: 320718286e5072c2ec8ab37a08857277c9a59ccb. The merged tree was confirmed identical. Windows Go 1.26.0 results are recorded in [PR #16](https://github.com/AliMoharramy/Axiom/pull/16) and [demo README](../../examples/README.md).

## Required final receipt

Use a clean checkout of the exact candidate; report SHA, tree, OS/architecture, go version, worktree status and actual commands/results. Preserve unrelated work. Do not edit the implementation unless a verified blocker requires correction.

| Gate | Candidate result |
|---|---|
| Committed Go blobs formatted (account for Windows CRLF) | Pending |
| go test -count=1 ./... | Pending |
| go vet ./... | Pending |
| go build ./... | Pending |
| git diff --check against A05 and worktree | Pending |
| Conventional Go baseline vs Axiom, five valid fixtures | Pending |
| Built CLI: check and D01–D05 exact logical JSON, exits and streams | Pending |
| Built CLI: AX303, AX402, AX501; malformed/limit e2e tests | Pending |
| Executable artifact path, platform, SHA-256 | Pending |
| Clean checkout reproduction and documentation consistency | Pending |

Build the final Windows executable in ignored bin/ or dist/. Do not commit binaries. If testing an additional platform, distinguish native execution from cross-compilation. No paid CI, network-dependent model APIs or external services.

Report actual observed output/exit summary, baseline test output and SHA-256 using Get-FileHash (PowerShell) or sha256sum (where available). Do not invent test counts or hashes. Record evidence against the exact tested source/tree; if a subsequent commit updates only the receipt, identify both commits and confirm Go source, fixtures and go.mod remain identical.

## Release gate

- [ ] A06 focused PR reviewed and accepted.
- [ ] Final verification receipt complete and tied to tested source.
- [ ] Report, demo and limitations reviewed by maintainer; course AI-disclosure rules checked.
- [ ] Explicit maintainer approval of the submission package and private v0.1.0 tag/release.
- [ ] After approval, create release/tag from accepted main and verify target; keep repository private.
- [ ] Close Issue #7 only after required release gate, or explicitly record outstanding work.

No release has been created by this preparation. See [release notes draft](release-notes.md).
