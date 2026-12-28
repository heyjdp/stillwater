---
id: F16
title: Reading affordances
aliases:
  - F16
tags:
  - fix
  - ui
severity: medium
status: done
phase: 5
area: ui
review_finding: 
files:
  - internal/ui/app.go
  - internal/store/store.go
depends_on:
  - "[[F12 Run against real feeds]]"
created: 2026-12-17
---

# F16: Reading affordances

## Problem
Everyday reading actions are missing: there's no mark-all-read, no unread-only filter, and no keyboard navigation between cards (only Esc/Backspace to leave the reader).

## Impact
Clearing a backlog is tedious; power users can't move through the grid from the keyboard.

## Fix
- **Mark all read** (per feed and for "All feeds"): set items read, update the ball and header count.
- **Unread-only filter**: a quiet toggle that restricts the grid to unread items.
- **Keyboard navigation**: arrow/j-k to move the grid selection, Enter to open.

## Acceptance criteria
- [x] Mark-all-read updates store, balls and the header count
- [x] Unread-only toggle filters the grid and persists for the session
- [x] Arrow/Enter navigation works without breaking the Esc/Back behaviour

## Done (2026-12-18)
Three quiet additions, all in `app.go`:
- **Mark all read** — header button (`theme.ConfirmIcon`) → `App.MarkAllRead` sets `Read=true` on every item in the current view (`u.items`: all feeds, a category, or one feed), `Save`, `Reload`. Clears the rail balls (`HasUnread`) and updates the header count. Test: `ui.TestMarkAllRead`.
- **Unread-only filter** — header eye toggle (`VisibilityOffIcon` ↔ `VisibilityIcon`, medium importance when on) → `App.toggleUnreadOnly`/`unreadOnly`. `Reload` filters `u.items` to unread (the header count still totals all unread, with a "· unread only" suffix). Session-scoped. Test: `ui.TestUnreadOnlyFilter`.
- **Keyboard navigation** — `App.onKey` (wired via `SetOnTypedKey`): arrows move `u.cursor` (Left/Right ±1, Up/Down ±`gridColumns()`), Enter/Space opens, Esc clears the ring or backs out of the reader. `card(it, focused)` draws a primary-colour ring on the focused card; `moveCursor` clamps and `RefreshItem`+`ScrollTo`s. `Reload` keeps the cursor in range after the list shrinks. Tests: `ui.TestKeyboardCursorMoves`, `ui.TestCursorStaysInRangeAfterReload`.

## Related
- [[New-items Baseline]] · [[Roadmap]]
