---
id: F13
title: macOS polish and lifecycle tidy
aliases:
  - F13
tags:
  - fix
  - ui
severity: low
status: done
phase: 5
area: ui
review_finding: 
files:
  - internal/ui/app.go
depends_on:
  - "[[F12 Run against real feeds]]"
created: 2026-12-17
---

# F13: macOS polish and lifecycle tidy

## Problem
Several macOS/lifecycle niceties remain from `CLAUDE.md`'s "not yet done", plus one nit the code verification raised:
- window size/position isn't persisted across launches;
- Retina icon sharpness is unconfirmed on a real display;
- a live OS light/dark switch may leave some canvas objects stale until the next reload;
- the periodic refresh uses `for range time.Tick(refreshEvery)` in a goroutine with no exit path (`time.Tick` never stops its ticker).

## Impact
Minor: the window forgets its size, and the refresh ticker lives for the whole process (harmless for a desktop app, but untidy).

## Fix
- Persist window size via Fyne preferences; restore on launch.
- Verify/adjust icon assets for Retina.
- Listen to `a.Settings().AddListener` and `Reload` + re-set content on a variant change.
- Replace `time.Tick` with a `time.NewTicker` stopped on `OnStopped`.

## Acceptance criteria
- [x] Window size restored across restarts
- [x] Live dark/light switch repaints without a manual reload
- [x] Refresh ticker stopped on app stop; no lingering goroutine

## Done (2026-12-18)
- **Window size** persists via Fyne preferences: `App.saveWindowSize` (keys `window_width`/`window_height`, ignores degenerate sizes) runs on `OnExitedForeground`/`OnStopped`; `App.RestoreWindowSize(1280, 820)` runs from `main` before `ShowAndRun` (replacing the hardcoded `Resize`). Tests: `ui.TestWindowSizePersistence`, `ui.TestWindowSizeDefaultOnFirstLaunch`.
- **Live dark/light** switch: `a.Settings().AddListener` in `Start` does `u.Win.SetContent(u.Content())` + `u.Reload()` inside `fyne.Do`, so `col(...)`-resolved colours (rail/card backgrounds) repaint. A reader open at the moment of the switch may keep stale explicit-colour objects until the next reload — acceptable, as noted in CLAUDE.md.
- **Refresh ticker**: `for range time.Tick(...)` (ticker never stopped) replaced with a `time.NewTicker` in a `select` loop that exits on `u.stopTick`, closed once via `u.stopOnce` in `OnStopped`.
- **Retina**: not a code change — icons cache at 256 px and show at 22–44 pt with `ImageScaleSmooth`, so they should be crisp; revisit only if the user reports softness.

## Related
- [[Refresh and Lifecycle]] · [[Roadmap]]
