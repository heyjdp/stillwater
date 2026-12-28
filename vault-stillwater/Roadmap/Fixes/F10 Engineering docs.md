---
id: F10
title: Engineering docs
aliases:
  - F10
tags:
  - fix
  - docs
severity: medium
status: done
phase: 3
area: docs
review_finding: "#5"
files:
  - LICENSE
  - CHANGELOG.md
  - DESIGN.md
  - GLOSSARY.md
  - README.md
  - CLAUDE.md
created: 2026-12-17
---

# F10: Engineering docs

## Problem
No `LICENSE`, `CHANGELOG`, `DESIGN` or `GLOSSARY`; the README and CLAUDE.md still described the old flat layout and `go run .`.

## Impact
No stated licence; no changelog to drive release notes; no architecture or vocabulary reference; handoff docs that no longer matched the code.

## Fix (as shipped)
- `LICENSE`: BSD-3-Clause (matching `vlt`).
- `CHANGELOG.md`: Keep-a-Changelog, with the dated `[0.1.0]` section the release-notes script requires.
- `DESIGN.md` and `GLOSSARY.md`: architecture and vocabulary, in `vlt`'s style (this vault's [[Architecture Overview]] and [[New-items Baseline]] go deeper).
- Updated `README.md` and `CLAUDE.md` for the new layout, `make` targets, CI, packaging and dependency updates.

## Acceptance criteria
- [x] CHANGELOG parses with `release-notes.sh` for `v0.1.0`
- [x] Docs' commands and paths match the code
- [x] "no counts" wording reconciled with the muted header count (spec forbids *badges*, not a quiet line)

## Outcome
Shipped; documentation verification found every load-bearing claim accurate. Minor fixes applied after review: the "no counts" wording, residual `internal/…` path references, a stale dependabot cross-reference, and the `make check` step list.

## Related
- [[2026-12-17 Quality Uplift]] · [[Architecture Overview]] · [[Roadmap]]
