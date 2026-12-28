---
id: F01
title: Restructure to cmd and internal
aliases:
  - F01
tags:
  - fix
  - layout
severity: high
status: done
phase: 1
area: layout
review_finding: "#1"
files:
  - cmd/stillwater/main.go
  - internal/store/store.go
  - internal/fetch/fetch.go
  - internal/htmlrt/htmlrt.go
  - internal/ui/app.go
created: 2026-12-17
---

# F01: Restructure to cmd and internal

## Problem
The project was flat: `main.go` plus `store/`, `fetch/`, `htmlrt/`, `ui/` at the module root. The house standard (`CLAUDE.md`, and the sibling [[Architecture Overview|vlt layout]]) is a thin `cmd/<app>/main.go` entry point over `internal/*` packages, so boundaries are compiler-enforced.

## Impact
Divergence from the standard; packages were importable by any future external module; no clear entry-point/implementation split.

## Fix (as shipped)
1. Moved `store/ fetch/ htmlrt/ ui/` under `internal/`; moved `main.go` to `cmd/stillwater/main.go`.
2. Rewrote every import path `github.com/heyjdp/stillwater/<pkg>` → `.../internal/<pkg>`. The module-path `User-Agent` string in `fetch.go` was deliberately left unchanged.
3. Updated `go run .` → `go run ./cmd/stillwater` and the screenshot target to `./internal/ui` across README, CLAUDE.md and the Makefile.

## Acceptance criteria
- [x] `go build ./...`, `go vet ./...`, `go test ./...` all pass after the move
- [x] No stale `heyjdp/stillwater/{store,fetch,htmlrt,ui}` imports remain
- [x] `User-Agent` still reads `github.com/heyjdp/stillwater/0.1 (+desktop feed reader)`

## Outcome
Shipped in the quality uplift; verified by the independent code pass (imports clean, `User-Agent` intact). See [[2026-12-17 Quality Uplift]].

## Related
- [[Architecture Overview]] · [[Roadmap]]
