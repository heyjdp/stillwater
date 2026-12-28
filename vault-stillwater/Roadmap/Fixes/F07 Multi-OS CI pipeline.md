---
id: F07
title: Multi-OS CI pipeline
aliases:
  - F07
tags:
  - fix
  - ci
severity: high
status: done
phase: 3
area: ci
review_finding: "#3"
files:
  - .github/workflows/ci.yml
depends_on:
  - "[[F01 Restructure to cmd and internal]]"
created: 2026-12-17
---

# F07: Multi-OS CI pipeline

## Problem
There was no CI. Nothing enforced lint, tests, the vulnerability scan or a buildable tree across the three target OSes.

## Impact
Regressions, formatting drift, and newly-published CVEs could land unnoticed; the macOS/Windows code paths were never exercised automatically.

## Fix (as shipped)
`.github/workflows/ci.yml`, modelled on `vlt`:
- **lint** (golangci-lint, pinned v2.15.0; also checks formatting) + release-notes test.
- **workflow-lint** (actionlint, zizmor, shellcheck).
- **test** matrix on Linux/macOS/Windows: `go vet`, `go test -race -shuffle=on`; Linux also runs `go mod tidy -diff`/`verify` and coverage.
- **vuln** (govulncheck), also weekly on a schedule.
- **build** native cgo on all three OSes (Fyne can't cross-compile with `CGO_ENABLED=0`).
- Hardened: `permissions: contents: read`, all `uses:` SHA-pinned with version comments, `persist-credentials: false`, packaging jobs use `cache: false`.

## Acceptance criteria
- [x] `actionlint` and `zizmor` clean on the workflow
- [x] Job graph correct (packaging `needs` the checks; release gated on `v*` tags)
- [ ] First real run is green on all three OSes — pending [[F11 Publish to GitHub]]

## Outcome
Shipped and statically verified (actionlint exit 0; zizmor no findings; all six actions SHA-pinned). It has not yet executed on GitHub because the project isn't published.

## Related
- [[F08 Dependabot and lefthook]] · [[F09 macOS and Linux packaging]] · [[F11 Publish to GitHub]] · [[Roadmap]]
