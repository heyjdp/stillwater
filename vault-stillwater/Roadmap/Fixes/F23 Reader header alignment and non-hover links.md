---
id: F23
title: Reader header alignment and non-hover links
aliases:
  - F23
tags:
  - fix
  - ui
  - reader
  - htmlrt
severity: low
status: done
phase: 6
area: ui
review_finding:
files:
  - internal/ui/app.go
  - internal/htmlrt/htmlrt.go
created: 2026-12-17
---

# F23: Reader header alignment and non-hover links

Two small reader-view fixes.

## 1. Favicon vertically centred in the header
The reader header is an `HBox`: `[favicon] [site name · age]`. The favicon (22 px) sat top-aligned against the text, so it looked high. Fyne's horizontal box **stretches each child to the row height**, so wrapping *both* the favicon and the text in `container.NewCenter` centres them on the same vertical line. (Previously only the text was centred, within its own min height, which did nothing.)

```go
src := container.NewHBox(
    container.NewCenter(FeedIcon(it.Feed, 22)),
    container.NewCenter(small(it.Feed.Title+"  ·  "+ago(u.Now(), it.When()), col(colorOnSurfaceVar))),
)
```

## 2. Inline links no longer react to hover
Links were `widget.HyperlinkSegment`. On mouse-over, Fyne's `Hyperlink` shows an underline **and** calls `Refresh()` → `syncSegments()`, which re-measures the text via the widget's theme. Under the reader's scaled theme-override that re-measure changed the rendered size, so the hovered link's text jumped size and the line spacing around it shifted — visibly jarring.

Fix: render `<a>` with a custom **`linkSegment`** that produces a **`steadyLink`** — a `widget.Hyperlink` whose `MouseIn`/`MouseMoved`/`MouseOut` are no-ops. With hover inert, `hovered` never flips, so there is no underline, no `Refresh`, no re-measure, and no line-spacing shift. `Tapped` is inherited, so clicking still opens the URL.

Key points:
- `linkSegment` embeds `widget.HyperlinkSegment` and overrides only `Visual`/`Update` to build/refresh a `steadyLink`, wrapped in `unpadLayout` — a local copy of Fyne's unexported `unpadTextWidgetLayout` that cancels the widget's inner padding so inline link text lines up with surrounding rich text. Single-line links therefore look identical to before, minus hover.
- Event dispatch targets the `*steadyLink` object in the widget tree, so the no-op hover methods win regardless of what `CreateRenderer`'s internal `ExtendBaseWidget` sets.
- Trade-off: RichText word-wraps only `*TextSegment` and `*widget.HyperlinkSegment` (exact type switch). `*linkSegment` is neither, so it is laid out as an **atomic inline** segment — a link long enough to wrap across lines is not split. Acceptable for article prose, where inline links are short; revisit if long raw-URL links overflow the 760 pt column.

## Acceptance criteria
- [x] Favicon and site name share a vertical centre line in the reader header
- [x] Hovering an inline link changes nothing (no underline, no size/line-height change)
- [x] Clicking an inline link still opens it in the browser
- [x] `plain()` test helper and `TestConvert` updated for the new segment type; `TestLinksUseSteadyNonHoverSegment` added

## Related
- [[Reading Flow]] · [[F21 Reading comfort and clean reader]] · [[ADR-002 Render article HTML as RichText]] · [[Roadmap]]
