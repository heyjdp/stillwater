---
id: F18
title: Long-page limits and lazy images
aliases:
  - F18
tags:
  - fix
  - reader
severity: low
status: done
phase: 6
area: reader
review_finding: 
files:
  - internal/htmlrt/htmlrt.go
  - internal/ui/app.go
depends_on:
  - "[[F12 Run against real feeds]]"
created: 2026-12-17
---

# F18: Long-page limits and lazy images

> [!warning] Later superseded — read for current behaviour
> The lazy-image goal shipped and still holds, but the implementation below has since moved and changed:
> - **All of this logic now lives in `internal/reader`** (extracted from `app.go` behind a `Fetcher` seam). `App.LoadArticle` → `reader.Load`; `App.placeholder`/`App.capSegments` → `reader`'s now-unexported `placeholder`/`capSegments`; the streaming loop is `reader.Stream`.
> - **`maxImages` is now 60** (in `internal/reader`), not 30.
> - **The "coalesce refreshes" follow-up below was replaced by per-block refresh.** Instead of one big RichText refreshed on a 400 ms timer (`readerRefreshEvery`, which no longer exists), the reader is a **column of per-image blocks** (`reader.splitBlocks`); `reader.Stream` refreshes **only the block holding the image that just arrived**. See [[Reading Flow]].

## Problem
A very long article is converted and rendered in full, and all its images (up to `maxImages = 30`) are downloaded up front before the reader fills in. On a huge page this is slow and memory-heavy.

## Impact
Noticeable delay and memory spikes on long, image-heavy articles; the reader shows the spinner longer than necessary.

## Fix
- Cap or paginate very long converted content (a sensible segment/word ceiling with a "continue on the web" affordance).
- Load reader images lazily — render text first, then fetch and swap in images as they arrive, rather than blocking the whole conversion on downloads.

## Acceptance criteria
- [x] A pathologically long page renders promptly and within a bounded memory budget
- [x] Images appear progressively; text is readable before they finish
- [x] Excerpt/Convert behaviour for normal pages is unchanged

## Done — lazy / incremental images (2026-12-17)
Prompted by image-heavy Vogue listicles (e.g. "14 easy-to-copy celebrity beauty looks"): the reader used to block on the infinite spinner until **all** images had downloaded, so the app looked hung.

- `htmlrt` no longer downloads during conversion. `ImageFunc` now returns a **placeholder** URI immediately; each image's `*widget.ImageSegment` and source `*url.URL` are recorded in `Page.Images` (new `ImageRef` type), and `Fragment` returns the same list. A shared `conv.images` pointer collects them across list sub-conversions.
- `App.LoadArticle` returns `(segs, []*htmlrt.ImageRef)`; its `img` closure just hands out the placeholder (still capped at `maxImages`, http/https only).
- `App.Open` renders the text as soon as the page converts, then downloads the real images **one at a time, top to bottom** on the background goroutine, setting `ref.Seg.Source` and `rt.Refresh()` inside `fyne.Do` for each. Verified against Fyne v2.8.5: `RichText.Refresh` → `seg.Update(cachedVisual)` re-reads `Source`, so the picture swaps in place.
- The faint placeholder PNG (1400×260, grey α≈0x30) is generated once into the image cache (`App.placeholder`, `sync.Once`).
- Leaving the reader cancels in-flight loads: `App.readerCancel` (guarded by `readerMu`), set in `Open`, cleared/called in `showGrid`.

### Follow-up — scroll stayed blocked (2026-12-17)
First pass loaded images off-thread but called `rt.Refresh()` **once per image**. `rt.Refresh()` re-wraps and re-lays-out the whole (long) page on the UI thread, so on a dozen-plus-image page the UI goroutine was pinned doing back-to-back layouts and scroll input couldn't get through — the downloads being off-thread didn't help. Fix: **coalesce refreshes**. The loader sets each `Source` as it arrives but refreshes at most once per `readerRefreshEvery` (400 ms), with a final refresh for the last batch. `fyne.Do` is async (enqueues onto the UI goroutine; `fyne.DoAndWait` is the blocking one), so the throttle is a wall-clock check in the loader goroutine. The page now scrolls while images stream in.
- Tests: `TestConvertCollectsImagesForLazyLoad` (placeholders + correct src/alt refs, text present without downloading); existing dedup/chrome tests still green; `demo_test` loads images synchronously so the reader screenshot is unchanged.

## Done — long-page cap (2026-12-18)
`App.capSegments` truncates the converted page at `maxReaderSegments` (4000; ordinary articles are far below), appending a quiet `readerNote` ("… truncated here — use Open in browser for the rest") and dropping any `ImageRef`s past the cut so their downloads don't run. RichText lays the whole page out on the UI thread, so this keeps a pathological page responsive. Test: `ui.TestCapSegmentsTruncates`.

## Related
- [[Reading Flow]] · [[ADR-002 Render article HTML as RichText]] · [[F21 Reading comfort and clean reader]] · [[Roadmap]]
