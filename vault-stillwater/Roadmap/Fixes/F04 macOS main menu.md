---
id: F04
title: macOS main menu
aliases:
  - F04
tags:
  - fix
  - ui
severity: medium
status: done
phase: 2
area: ui
review_finding: "#9"
files:
  - internal/ui/app.go
created: 2026-12-17
---

# F04: macOS main menu

## Problem
There was no application menu, so the two primary actions (add a feed, refresh) had no menu entry and no keyboard shortcut — not native-feeling on macOS. `CLAUDE.md` listed this under "not yet done".

## Impact
No ⌘N / ⌘R; discoverability of Add Feed and Refresh rested on the rail `+` and the header button alone.

## Fix (as shipped)
Added `App.installMenu`, called from `build()`:
- **Add Feed…** → `ShowAddDialog`, shortcut `desktop.CustomShortcut{KeyN, KeyModifierShortcutDefault}` (⌘N on macOS).
- **Refresh** → `RefreshAll(true)`, shortcut `⌘R`.

Fyne supplies the system application menu (About, Quit) itself; this adds a "Feeds" menu. Menu callbacks run on the UI goroutine, so the direct store reads are correctly threaded.

## Acceptance criteria
- [x] `fyne.io/fyne/v2/driver/desktop` imported; menu set via `Win.SetMainMenu`
- [x] Headless UI tests still pass (`TestDemo` exercises `build()`)
- [ ] Shortcuts confirmed on a live macOS GUI — pending [[F12 Run against real feeds]]

## Outcome
Shipped; code verification confirmed the shortcuts/handlers and that `build()` runs after the window exists, so `SetMainMenu` is safe.

## Related
- [[Reading Flow]] · [[Roadmap]]
