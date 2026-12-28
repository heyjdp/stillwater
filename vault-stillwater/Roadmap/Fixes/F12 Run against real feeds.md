---
id: F12
title: Run against real feeds
aliases:
  - F12
tags:
  - fix
  - validation
severity: high
status: todo
phase: 4
area: validation
review_finding: 
files:
  - internal/fetch/fetch.go
  - internal/htmlrt/htmlrt.go
  - internal/ui/app.go
depends_on:
  - "[[F11 Publish to GitHub]]"
created: 2026-12-17
---

# F12: Run against real feeds

## Problem
The app has only ever been exercised headlessly against the six fake sites in `internal/ui/demo_test.go`. It has **never fetched a real feed** or been confirmed on a live macOS GUI. `CLAUDE.md`'s "not yet done" lists this first.

## Impact
Unknown real-world behaviour: feed-discovery edge cases, odd icon formats, messy article HTML, layout on real content, Retina sharpness, and live dark-mode switching are all unverified.

## Fix
1. Build/launch the app (`go run ./cmd/stillwater` or `make package-mac`) and subscribe to the owner's real feeds.
2. Note and fix: discovery misses, icon fetch/format failures, reader mis-selection or chrome leaks, card/rail layout issues, slow or huge pages.
3. Capture concrete failures as their own fix notes and feed them into phases 5–6.

## Acceptance criteria
- [ ] A representative set of real feeds added, refreshed and read without crashes
- [ ] Icons resolve (or fall back to letter tiles) for each
- [ ] The reader renders real articles acceptably, with graceful fallback
- [ ] Any defects filed as `F##` notes

## Related
- [[Reading Flow]] · [[F14 Feed management]] · [[F17 Conditional GET and per-feed errors]] · [[Roadmap]]
