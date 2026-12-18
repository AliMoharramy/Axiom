# A06 release verification gate

Status: verification completed for the A06 candidate on 2026-12-18. Technical review and explicit maintainer approval were recorded on 2026-12-18.

Accepted A05 main: `ae3a9532e21c875e5a12d2f302bfe6adcf06411d`. A05 tested head: `320718286e5072c2ec8ab37a08857277c9a59ccb`; the merged tree was confirmed identical. Earlier A05 receipts are in [PR #16](https://github.com/AliMoharramy/Axiom/pull/16) and the [demo README](../../examples/README.md).

## Tested candidate and environment

- Branch: `docs/a06-academic-release`
- Tested source commit: `f80e70ec2f812077ad457350694474d0755333cf`
- Tested Git tree: `0f308ba4af97c58e5ceb76876fbfff52e5e326d2`
- Initial checkout: clean at the tested commit; all checks below ran against that source.
- Go: `go1.26.0 windows/amd64` (`GOOS=windows`, `GOARCH=amd64`)
- Platform tested: native Windows/amd64. No Unix execution is claimed.

## Required final receipt

Use a clean checkout of the exact candidate; report SHA, tree, OS/architecture, go version, worktree status and actual commands/results. Preserve unrelated work. Do not edit the implementation unless a verified blocker requires correction.

| Gate | Candidate result |
|---|---|
| Committed Go files formatted (Windows CRLF handled) | PASS: copied tracked Go files to temporary files with CRLF normalized; `gofmt -l` reported none |
| `go test -count=1 ./...` | PASS: all packages |
| `go vet ./...` | PASS |
| `go build ./...` | PASS |
| `git diff --check` | PASS: worktree and `ae3a9532e21c875e5a12d2f302bfe6adcf06411d...HEAD` |
| Conventional Go baseline vs Axiom, five valid fixtures | PASS: all five matched expected decisions; see result table below |
| Built CLI: check and D01–D05 exact decoded JSON, exits and streams | PASS: all matched; trace order verified |
| Built CLI: AX303, AX402, AX501; malformed/limit end-to-end tests | PASS: expected exits/streams; all 16 named `TestBuiltCLIEndToEnd` subtests passed |
| Executable artifact path, platform, SHA-256 | PASS: Windows/amd64 artifact details below |
| Clean tested checkout and documentation consistency | PASS: checks ran from the initially clean exact candidate; report, guide and receipts were reviewed against observed behavior |

### Conventional Go baseline results

Observed with `go test -count=1 -v ./examples/baseline`:

| Fixture | Expected | Go baseline | Axiom | Axiom trace events | Result |
|---|---|---|---|---:|---|
| D01-review-missing | review | review | review | 1 | PASS |
| D02-deny-identity | deny | deny | deny | 2 | PASS |
| D03-deny-amount | deny | deny | deny | 3 | PASS |
| D04-allow | allow | allow | allow | 4 | PASS |
| D05-review-first | review | review | review | 1 | PASS |

### Built Windows CLI receipts

- Path: `D:\macbook\Axiom\bin\axiom-a06-f80e70e.exe` (ignored by Git)
- Built from source commit: `f80e70ec2f812077ad457350694474d0755333cf`
- Go/platform: `go1.26.0 windows/amd64`
- Size: `3,510,272` bytes
- SHA-256: `9B903A9D8B5094F8B2D6999B390E82BED44B85AFFD549E080A855F21611C5E59`

The binary was invoked directly from the repository root. `axiom check examples/withdrawal.ax` exited 0 with exactly `OK` plus a newline on stdout and empty stderr. D01–D05 each exited 0, emitted one newline-terminated JSON object on stdout, emitted nothing to stderr, and matched the corresponding `examples/expected/*.json` decoded object, including trace order:

| Fixture | Outcome | Trace sequence | Exit |
|---|---|---|---:|
| D01-review-missing | review | `1:true` | 0 |
| D02-deny-identity | deny | `1:false, 2:true` | 0 |
| D03-deny-amount | deny | `1:false, 2:false, 3:true` | 0 |
| D04-allow | allow | `1:false, 2:false, 3:false, 4:fallback` | 0 |
| D05-review-first | review | `1:true` | 0 |

The D04 JSON stdout was byte-identical on a repeated invocation. Human-readable D04 output was `allow: Decision requirements satisfied` plus a newline, with exit 0 and empty stderr. Negative executable receipts:

| Example | Diagnostic | Exit | stdout | stderr |
|---|---|---:|---|---|
| `examples/invalid/unchecked-evidence.ax` (`check`) | AX303 | 3 | empty | text diagnostic |
| `examples/fixtures/invalid-duplicate.json` (`run --json`) | AX402 | 2 | empty | one structured JSON diagnostic |
| `examples/invalid/arithmetic.ax` with `examples/fixtures/empty.json` (`run --json`) | AX501 | 4 | empty | one structured JSON diagnostic |

The 16 named CLI end-to-end subtests also passed: success formatting, all five fixture JSON results, repeatability and human output, AX303/AX402/AX501 handling, unknown decision and usage/file errors, oversized source (AX601), oversized and nested host input (AX402), and the evaluation step limit (AX602). JSON-mode failures emitted one diagnostic to stderr and no stdout.

The academic [report](report.md) now records the observed Go baseline comparison. The Persian [defense guide](defense-fa.md) was checked against the CLI output, trace behavior and runtime limits. Neither document claims research superiority or real financial effects.

The first receipt update (`3395718dba619b5870a2a744b73cb24612c111de`, tree `aa175e82672b63e1e15238a4bfee7939bf4170c8`) changes only this receipt and the academic report. Subsequent final-review edits are documentation-only. The exact reviewed head and source-equivalence check are recorded in [PR #17](https://github.com/AliMoharramy/Axiom/pull/17); no independent rerun or binary rebuild is claimed by the review assistant.

Build the final Windows executable in ignored bin/ or dist/. Do not commit binaries. If testing an additional platform, distinguish native execution from cross-compilation. No paid CI, network-dependent model APIs or external services.

Report actual observed output/exit summary, baseline test output and SHA-256 using Get-FileHash (PowerShell) or sha256sum (where available). Do not invent test counts or hashes. Record evidence against the exact tested source/tree; if a subsequent commit updates only the receipt, identify both commits and confirm Go source, fixtures and go.mod remain identical.

## Release gate

- [x] A06 focused PR reviewed and accepted; merged as `cfda2175d10ce39701ef2a2cd6778549bf6e2e11` with reviewed tree `f2813c9d5cb170ce58c80338a0c79805f3e817fe`.
- [x] Final verification receipt complete and tied to tested source.
- [x] Report, demo and limitations reviewed; maintainer accepted the submission and AI-assistance disclosure on 2026-12-18 (course policy itself was not independently inspected by the reviewer).
- [x] Explicit maintainer approval of the submission package and private v0.1.0 tag/release.
Publication and closure are operational steps recorded separately in [Issue #7](https://github.com/AliMoharramy/Axiom/issues/7): create the private release/tag from accepted main, verify its exact target and close the issue only after that gate. The release-finalization commit updates Markdown only; the recorded executable is from the tested source, not a rebuild of the tag. See [release notes](release-notes.md).
