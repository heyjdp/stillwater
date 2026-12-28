---
id: F15
title: Rail icon tooltips
aliases:
  - F15
tags:
  - fix
  - ui
severity: low
status: done
phase: 5
area: ui
review_finding: 
files:
  - internal/ui/widgets.go
  - internal/ui/app.go
depends_on:
  - "[[F12 Run against real feeds]]"
created: 2026-12-17
---

# F15: Rail icon tooltips

> [!danger] Reverted — tooltips are NOT in the app
> The hover label described in "Done" below was **tried and then removed**. The popup flickered on every pixel of mouse movement (each `MouseMoved` re-placed it, which re-entered the hover state), and the feed name wasn't worth it — names are already on the cards and in the reader header. `App.showTip`/`hideTip`, `railTile`'s hover wiring and the `desktop.Hoverable` implementation on `tap` **no longer exist**. This note is kept as a record of the attempt; the rail has no tooltips.

## Problem
The rail is two icons wide with no labels, so a feed's name only appears on its cards and in the grid header. With many feeds, telling similar icons apart is hard.

## Impact
Discoverability: the user can't see which feed an icon is without selecting it.

## Fix
Add a hover tooltip (or a hover label) showing the feed title on each rail tile — Fyne 2.8 has tooltip support; otherwise a lightweight hover overlay on the `tap` widget.

## Acceptance criteria
- [x] Hovering a rail icon shows the feed title
- [x] No layout shift; respects the calm aesthetic
- [x] Works in light and dark

## Done (2026-12-18)
Fyne 2.8.5 has **no** native tooltip API (checked), so a lightweight hover label was built: `tap` now implements `desktop.Hoverable` (`MouseIn`/`MouseMoved`/`MouseOut`) with `onIn`/`onOut` callbacks. `railTile` wires them to `App.showTip(name, at)` / `hideTip`, which reuse a single `widget.PopUp` (a padded `widget.Label`) shown via `ShowAtPosition`, offset `(+14,+10)` from the cursor so it doesn't sit under the pointer and flap the hover state. The "All feeds" tile shows "All feeds". Tapping a tile also calls `hideTip`. No layout shift (it's an overlay); themed label works in light/dark.

## Related
- [[Architecture Overview]] · [[Roadmap]]
