---
id: F14
title: Feed management
aliases:
  - F14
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

# F14: Feed management

> [!warning] Superseded in part — read for current behaviour
> Two things below describe how the code looked at the time of this fix and have since changed:
> - **The feed context menu is now Remove-only.** The *Rename…* and *Change category…* menu items (`showRenameFeed`/`App.RenameFeed`/`showChangeCategory`/`ui.TestRenameFeed`) were **removed**: a feed's name is first-class (there is deliberately no feed-rename) and its category is changed by **dragging** between rail sections. Those symbols and that test no longer exist.
> - **Drag mechanics moved to `internal/ui/rail.go`.** The `rail` struct now owns them as `dragTo`/`drop`/`highlight`/`sectionAt`; the old `app.go` names (`dragFeedTo`, `dragLayer`, `highlightDropTarget`, `dropFeed`, `App.sections`, `railSection`) are gone.
> - **Selection state moved to a `selection` type** (`internal/ui/selection.go`). The `App.selected`/`App.selectedCat` fields below no longer exist: `SelectCategory`/`SelectFeed`/`RemoveFeed`/`RenameCategory` delegate to `selection` verbs, and the "Category view" bullet's logic (set the category, clear the single feed, fall back to all feeds when a category empties) now lives in `selection.resolve`.
>
> *Remove feed*, drag-to-recategorise, category view, and OPML import/export are all still shipped as described.

## Problem
There is no way to remove, rename, or recategorise a feed, and no OPML import/export. Feeds can only be added.

## Impact
A mistyped or unwanted feed is permanent; categories can't be reorganised; subscriptions can't be migrated in or out of other readers.

## Fix
- A right-click (and menu) action on a rail icon: **Remove**, **Rename**, **Change category**.
- Store methods for remove/rename/recategorise (keeping ranking and the open log consistent).
- OPML import (bulk add with categories) and export.

## Acceptance criteria
- [x] Remove/rename/recategorise from the rail, persisted
- [x] OPML round-trips (export then import reproduces feeds + categories)
- [x] Store operations covered by tests

## Done — remove feed (2026-12-17)
Right-click / two-finger tap on a rail feed icon shows a context menu with **Remove feed**; after a confirm dialog the feed is unsubscribed.

- `tap` (widgets.go) gained `onSecondary` + `TappedSecondary`; `railTile` wires it for real feeds (not the All-feeds or + tiles). `showFeedMenu` pops `widget.ShowPopUpMenuAtPosition` at `e.AbsolutePosition`.
- `confirmRemoveFeed` → `dialog.ShowConfirm` (destructive, so it asks first) → `App.RemoveFeed`: `Store.Remove`, clear `selected` if it was this feed, `Save`, `syncFeedsFile` (drops it from the portable `feeds.json`), `Reload`, `showGrid`. All on the UI goroutine (menu/dialog callbacks run there), so no `fyne.Do` needed.
- `Store.Remove(url)` (store.go) deletes the feed **and its `OpenEvent`s** (so ranking and `feeds.json` don't keep stale entries), returns whether it removed anything. Uses `slices.Delete`/`DeleteFunc`.
- Tests: `store.TestRemove` (feed + open events purged, unknown URL is false), `ui.TestRemoveFeed` (removed from store, other feed kept, selected resets to all, double-remove is a no-op).

## Done — change category by drag + category view (2026-12-18)
A feed icon can be dragged from one rail category to another, and a category heading is now clickable to show all its feeds.

- `tap` (widgets.go) gained `onDragged`/`onDragEnd` implementing `fyne.Draggable`; a press without movement still fires `Tapped`, so click-to-select is unaffected. `railTile` wires drag for real feeds.
- Drag mechanics (app.go): `dragFeedTo` floats a ghost `FeedIcon` in a top-level `dragLayer` (`container.NewWithoutLayout`, empty and input-transparent except mid-drag, stacked over the whole content in `Content`) and calls `highlightDropTarget`. `dropFeed` resolves the drop via `sectionAt` and calls `MoveFeed`. `sectionAt` hit-tests the pointer's Y against each category header using `fyne.CurrentApp().Driver().AbsolutePositionForObject`, bounded to the rail column's X range (`railWrap`). Headers are recorded per rebuild in `App.sections` (`railSection{name, anchor, label}`).
- `MoveFeed(f, displayCat)` maps the display name back to the stored category (`Uncategorised` → `""`), sets `f.Category`, `Save`, `syncFeedsFile`, `Reload`; no-op when unchanged.
- Category view (app.go): `SelectCategory` sets `selectedCat` (clearing single-feed `selected`); `Reload` fills the grid from `Store.ItemsForCategory` and titles it with the category; a selected category that loses its last feed falls back to all feeds (`Store.HasCategory` guard). The selected/ drop-target heading is recoloured to primary.
- Store (store.go): `ItemsForCategory` + `HasCategory`; `Items(nil)`/`ItemsForCategory` share a `merged` helper (newest first, capped at 500).
- Tests: `store.TestItemsForCategory` (case/space handling via `CategoryName`, Uncategorised, ordering, `HasCategory`), `ui.TestMoveFeedBetweenCategories` (move persists to disk, Uncategorised clears, no-op), `ui.TestSelectCategoryFiltersGrid` (filter, title, selection clearing, empty-category fallback).

## Done — rename + OPML (2026-12-18)
- **Rename**: rail context menu *Rename…* → `showRenameFeed` (a `dialog.ShowForm` prefilled with the title) → `App.RenameFeed` sets `f.Title` (trimmed; no-op if empty/unchanged), `Save`, `syncFeedsFile`, `Reload`. The URL is untouched, so ranking and the open log are unaffected. Also added *Change category…* (`showChangeCategory` → `MoveFeed`) as a keyboard-friendly alternative to dragging.
- **OPML**: `internal/store/opml.go` — `ExportOPML(Subscriptions)` and `ParseOPML([]byte)`. Categories map to outline nesting (feeds under a category outline; Uncategorised at top level); a feed's `category` attribute wins over nesting on import. UI: Feeds-menu *Import OPML…* (`App.ImportOPML`, `dialog.NewFileOpen` + `.opml/.xml` filter → `ParseOPML` → `ImportSubscriptions` (additive) → `RefreshAll` to pull items/icons → result dialog) and *Export OPML…* (`App.ExportOPML`, `dialog.NewFileSave`, default name `stillwater.opml`).
- Tests: `store.TestOPMLRoundTrip`, `store.TestParseOPMLCategoryAttribute`, `ui.TestRenameFeed`.

## Still to do
Possible extras only: reorder categories, bulk actions. Core feed management is complete.

## Related
- [[Architecture Overview]] · [[Storage Format]] · [[Roadmap]]
