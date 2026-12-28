---
id: F03
title: Idiomatic cleanups
aliases:
  - F03
tags:
  - fix
  - code
severity: low
status: done
phase: 1
area: code
review_finding: "#8"
files:
  - internal/ui/app.go
  - internal/ui/widgets.go
  - internal/htmlrt/htmlrt.go
  - internal/fetch/fetch.go
  - internal/store/store.go
depends_on:
  - "[[F02 golangci-lint v2 gate]]"
created: 2026-12-17
---

# F03: Idiomatic cleanups

## Problem
Small non-idiomatic spots the new lint gate ([[F02 golangci-lint v2 gate]]) and a read surfaced:
- a hand-rolled `itoa` reimplementing `strconv.Itoa` (`internal/ui/app.go`);
- a duplicated `if/else-if` in `htmlrt.collapse` where both branches wrote a space;
- `crypto/sha1` for cache-file names (weak-hash finding);
- unchecked `resp.Body.Close()`, `writePNG`'s `f.Close()`, and the fnv `h.Write` (errcheck/gosec);
- world-readable file modes (`0644`/`0755`).

## Impact
Lint findings; a needless reimplementation; `state.json` (private reading history) written group/other-readable.

## Fix (as shipped)
- `itoa` → `strconv.Itoa` (values are all non-negative; `ago()` guards negatives first).
- Collapsed the duplicated branch to a single `if space`.
- `sha1` → `sha256` for `hashOf` (non-security; truncated to 8 bytes).
- Explicitly handled/ignored the three error returns, with a note on `h.Write` (fnv never errors).
- Tightened modes to `0600` (`WriteFile`) and `0750` (`MkdirAll`) in `store.go` and `fetch.go`.

## Acceptance criteria
- [x] `golangci-lint run ./...` clean
- [x] `go test -race ./...` still passes (behaviour unchanged)

## Outcome
Shipped; code verification confirmed `collapse` behaviour is equivalent and no `itoa`/`sha1` callers remain.

## Related
- [[F02 golangci-lint v2 gate]] · [[Storage Format]] · [[Roadmap]]
