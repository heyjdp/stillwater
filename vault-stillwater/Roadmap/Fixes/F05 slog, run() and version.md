---
id: F05
title: slog, run() and version
aliases:
  - F05
tags:
  - fix
  - main
severity: medium
status: done
phase: 1
area: main
review_finding: "#7"
files:
  - cmd/stillwater/main.go
  - Makefile
created: 2026-12-17
---

# F05: slog, run() and version

## Problem
`main` called `log.Fatal` on startup errors, had no structured logging, and embedded no version, so builds were indistinguishable and errors terminated abruptly without deferred cleanup.

## Impact
No version in logs or window diagnostics; `log.Fatal` skips deferred cleanup; inconsistent with the house pattern (`vlt`'s `run() error` + `slog`).

## Fix (as shipped)
- `main` now calls `run() error`; on error it logs via `slog` and `os.Exit(1)`, so `run`'s own flow stays testable.
- `slog` text handler set as default; logs `starting stillwater` with the version.
- `var version = "dev"`, overridden by `-ldflags "-X main.version=$(VERSION)"` from the Makefile (git-describe based).
- `const appID = "io.github.heyjdp.stillwater"` documented as the identity that must match `FyneApp.toml`.

## Acceptance criteria
- [x] Startup behaviour preserved (theme, store load, cache fallback, window 1280×820, `Start`, `ShowAndRun`)
- [x] `make build` bakes in the version
- [ ] A `main_test.go` exercising `run()`'s non-GUI path — deferred (thin glue; `run` ends in the blocking `ShowAndRun`)

## Outcome
Shipped; code verification confirmed startup order and behaviour are unchanged. Tooling verification noted `cmd/stillwater` has no tests — acceptable for glue, tracked here.

## Related
- [[Architecture Overview]] · [[Roadmap]]
