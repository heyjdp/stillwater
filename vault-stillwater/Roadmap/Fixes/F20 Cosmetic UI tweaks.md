---
id: F20
title: Cosmetic UI tweaks
aliases:
  - F20
tags:
  - fix
  - ui
severity: low
status: done
phase: 5
area: ui
review_finding: 
files:
  - internal/store/store.go
  - internal/ui/app.go
  - internal/ui/theme.go
  - internal/ui/widgets.go
  - internal/fetch/fetch.go
created: 2026-12-17
---

# F20: Cosmetic UI tweaks

Four small presentation changes requested after first running the app on macOS.

## Changes (as shipped)

1. **Rail ball for any unread.** The blue ball now shows for `HasNew(baseline) || HasUnread()` — any feed with unread posts, not only posts new since the last visit. New `Feed.HasUnread()` in the store. It clears as posts are read, not merely on select. See [[New-items Baseline]] and [[Refresh and Lifecycle]].
2. **Category auto-complete.** The add-feed category box is now a small inline-completion entry (`completionEntry` in `widgets.go`): as you type it fills in the rest of the first matching category; Enter (or → / End) accepts, snapping to the option's exact spelling. The committed value is always just what you typed, so an unaccepted suggestion never leaks into a new category name. Replaces the plain `SelectEntry` dropdown.
3. **Bigger card type.** Card title and body are 25% larger, via dedicated theme sizes `sizeCardTitle` (20) and `sizeCardBody` (15) so only the cards grow, not the feed-header title.
4. **Shorter excerpt.** `fetch.ExcerptWords` 180 → 80 words.

## Why inline completion was hand-rolled
Fyne's `SelectEntry` shows an unfiltered dropdown, and `Entry` exposes no public text-selection or completion-popup API; `fyne.io/x/fyne`'s `CompletionEntry` could not be vetted/added offline (and risked a Fyne bump). The `completionEntry` wrapper uses only the public `Entry` surface (`TypedRune`/`TypedKey`/`FocusLost` overrides + `SetText`/cursor fields), tracking a `suffixLen` so `Committed()` can always recover the typed text.

## Tests
- `store`: `TestHasUnread`.
- `ui`: `TestFirstPrefixMatch`, plus `completionEntry` behaviour (type, accept, canonical casing, no-match verbatim, focus-lost drop, backspace) driven through a Fyne test app.
- `ui`: `TestDemo` excerpt assertion now checks `fetch.ExcerptWords` instead of a literal 180.

## Acceptance criteria
- [x] Ball shows for feeds with unread posts regardless of arrival time
- [x] Category box completes as you type; Enter accepts the exact option
- [x] Card title and body 25% larger than the base steps; feed-header title unchanged
- [x] Cards show the first 80 words
- [x] `make check` green (lint, race tests, vuln)

## Related
- [[New-items Baseline]] · [[Refresh and Lifecycle]] · [[Roadmap]]
