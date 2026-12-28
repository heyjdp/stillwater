---
title: 2026-12-17 Quality Uplift
tags:
  - review
date: 2026-12-17
scope: whole repository
reviewer: Claude Code
---

# Review: 2026-12-17 Quality Uplift

A full read of the repository against the sibling project `vlt` as the quality standard, with the toolchain run alongside, followed by the uplift and three independent verification passes (code, tooling, documentation).

> [!summary]
> The **Go code was already high quality** — idiomatic, well-documented, cleanly layered, with good tests. The gap was almost entirely **project infrastructure and layout**: a flat package layout, no lint config, no CI, no packaging, no engineering docs. All of that was added, modelled on `vlt`; the code changes were small cleanups plus the macOS menu and a reachable-CVE dependency bump.

## Toolchain results

### Before
| Check | Result |
|---|---|
| `go build ./...`, `go vet ./...` | ✅ clean |
| `go test ./...` | ✅ passes |
| `golangci-lint run` | ❌ installed v2.13.2 can't read Go 1.27 stdlib export data (needs ≥ v2.14) |
| `govulncheck` | ❌ 7 reachable vulns in `golang.org/x/image@v0.24.0` |
| CI / packaging / lint config / engineering docs | ❌ none present |

### After
| Check | Result |
|---|---|
| `go vet` · `golangci-lint run` | ✅ clean · **0 issues** |
| `golangci-lint fmt --diff` | ✅ clean (gofumpt + goimports) |
| `go mod tidy -diff` · `go mod verify` | ✅ clean · all modules verified |
| `go test -race -shuffle=on` | ✅ passes (store 75%, fetch 69%, htmlrt 81%, ui 65%) |
| `govulncheck` | ✅ **no vulnerabilities** |
| `actionlint` · `zizmor` · `shellcheck` · release-notes test | ✅ clean |
| `make build` · `make screenshots` | ✅ versioned binary · 5 PNGs |

## Findings

### Structure (the main gap)

| # | Finding | Fix |
|---|---|---|
| 1 | Flat layout (`main.go` + `store/ fetch/ htmlrt/ ui/` at the root); the house standard is `cmd/` + `internal/` | [[F01 Restructure to cmd and internal]] |
| 2 | No `.golangci.yml`; installed linter too old for Go 1.27 | [[F02 golangci-lint v2 gate]] |
| 3 | No multi-OS CI, no Dependabot, no git hooks | [[F07 Multi-OS CI pipeline]], [[F08 Dependabot and lefthook]] |
| 4 | No packaging or release path | [[F09 macOS and Linux packaging]] |
| 5 | No LICENSE, CHANGELOG, DESIGN or GLOSSARY | [[F10 Engineering docs]] |

### Code

| # | Finding | Fix |
|---|---|---|
| 6 | 7 reachable CVEs in `golang.org/x/image@v0.24.0` | [[F06 Upgrade off reachable CVEs]] |
| 7 | `main` used `log.Fatal`, no structured logging, no version | [[F05 slog, run() and version]] |
| 8 | Hand-rolled `itoa`, a duplicated `collapse` branch, `sha1` for cache keys, unchecked `Close`/`Write`, world-readable file modes | [[F03 Idiomatic cleanups]] |
| 9 | No macOS main menu (⌘N / ⌘R) | [[F04 macOS main menu]] |

### Verification (independent passes, 2026-12-17)

> [!success] All three verification agents returned PASS
> **Code:** no bugs or regressions introduced; the one standing nit (the unbounded `time.Tick` goroutine) predates the uplift → [[F13 macOS polish and lifecycle tidy]]. **Tooling:** all ten gates green; `cmd/stillwater` has no tests (thin glue, but the `run()` seam is unused) → [[F11 Publish to GitHub]] area. **Documentation:** every load-bearing claim matched the source; the only substantive catch was the "no counts" wording vs. the muted "N unread" header line — the spec forbids *badges* with counts, so the docs were aligned, not the code. Minor stale `internal/…` path references were tidied.

## Not yet verified by real use

The app has still never been run against real feeds, nor confirmed on a live macOS GUI (only headless `fyne/test` renders). That — and publishing to GitHub so the new CI/Dependabot/release actually run — is the top of the [[Roadmap]].

## Related
- [[Roadmap]]
- [[Architecture Overview]]
