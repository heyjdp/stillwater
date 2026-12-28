---
id: F02
title: golangci-lint v2 gate
aliases:
  - F02
tags:
  - fix
  - lint
severity: high
status: done
phase: 1
area: lint
review_finding: "#2"
files:
  - .golangci.yml
created: 2026-12-17
---

# F02: golangci-lint v2 gate

## Problem
There was no `.golangci.yml`, and the locally-installed `golangci-lint` v2.13.2 could not read Go 1.27's standard-library export data (`could not load export data … version 5 is greater than maximum supported version 4`), so no lint ran at all.

## Impact
No static-analysis or formatting gate; the one tool present was unusable on this toolchain.

## Fix (as shipped)
1. Added a v2 `.golangci.yml` mirroring `vlt`: `default: standard` plus `bodyclose, dupl, errorlint, gocritic, gosec, misspell, nilerr, nolintlint, revive, unconvert, unparam`; `gofumpt` + `goimports` formatters; strict `nolintlint` (require-specific, require-explanation, no unused).
2. Scoped `gosec` exclusions to this app's realities: `G107` in `internal/fetch/` (fetching a user-subscribed URL is the point; body is capped and timed), `G304` in `internal/(fetch|ui)/` (hash-named paths under the app's own cache/storage), `G115` globally.
3. Required `golangci-lint` **≥ v2.14** (CI pins v2.15.0) and documented it.

## Acceptance criteria
- [x] `golangci-lint config verify` passes
- [x] `golangci-lint run ./...` reports **0 issues**
- [x] `golangci-lint fmt --diff ./...` is clean

## Outcome
Shipped; tooling verification confirmed 0 issues and that the config is parsed, not silently ignored. Every real finding it surfaced was fixed in [[F03 Idiomatic cleanups]], not suppressed.

## Related
- [[F03 Idiomatic cleanups]] · [[F07 Multi-OS CI pipeline]] · [[Roadmap]]
