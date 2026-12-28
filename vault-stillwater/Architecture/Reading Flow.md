---
title: Reading Flow
tags:
  - architecture
created: 2026-12-17
---

# Reading Flow

What happens between tapping a card and seeing the rendered article. The reader fetches the post's own web page and renders its raw HTML as Fyne rich text, ignoring JavaScript; if the page can't be used it falls back to the feed's copy of the post. See [[ADR-002 Render article HTML as RichText]].

## From tap to article

```mermaid
sequenceDiagram
    autonumber
    participant U as User
    participant App as App (UI goroutine)
    participant St as store
    participant G as background goroutine
    participant Cl as fetch.Client
    participant H as htmlrt

    U->>App: tap card
    App->>St: RecordOpen(item) + Save()
    Note over St: marks Read, logs an OpenEvent (feeds ranking)
    App->>App: ShowReader(item, spinner)
    App->>G: go reader.Load(ctx, item)
    G->>Cl: Page(ctx, item.Link)
    Cl-->>G: raw HTML + final URL
    G->>H: Convert(doc, base, imageFunc)
    Note over H: imageFunc returns a placeholder at once (no download)
    H-->>G: segments (+ HasH1) + Images (seg↔src refs, ≤60)
    G->>G: splitBlocks → column of per-image / prose blocks
    G->>App: fyne.Do: show blocks; spinner.Hide()
    App->>G: go reader.Stream(ctx, apply=fyne.Do)
    loop each image, top to bottom
        G->>Cl: Image(ctx, src) — off the main thread
        Cl-->>G: cached local file URI
        G->>App: fyne.Do: ref.seg.Source = uri; Refresh() only that image's block
    end
```

> [!note] Why the open is recorded first
> `Open` records the open **before** the page is fetched, so ranking reflects intent even if the fetch fails. The reader then shows whatever it can — the converted page, or the feed's HTML with a short italic note explaining why the page couldn't be loaded.

## Content selection and fallback

`htmlrt.Convert` picks the main content, then the walk emits segments:

```mermaid
flowchart TD
    Parse["html.Parse(doc)"] --> Largest{"largest &lt;article&gt;?"}
    Largest -- yes --> Walk
    Largest -- no --> Main{"&lt;main&gt;?"}
    Main -- yes --> Walk
    Main -- no --> Body{"&lt;body&gt;?"}
    Body -- yes --> DropHdr["walk body,<br/>drop top-level &lt;header&gt;"]
    Body -- no --> Root["walk whole doc"]
    DropHdr --> Walk
    Root --> Walk
    Walk["walk: keep structure,<br/>skip chrome/scripts/embeds/hidden"] --> Segs{"segments non-empty?"}
    Segs -- yes --> Render["render in reader"]
    Segs -- no --> Fallback
    Parse -. fetch failed .-> Fallback["htmlrt.Fragment(item.Content)<br/>+ 'couldn't load the page' note"]
```

The `skipped` set drops `script, style, noscript, template, iframe, object, embed, svg, math, canvas`, form controls, `audio/video`, `nav, aside, footer, dialog, menu, head, link, meta`, and hidden elements (`hidden`, `aria-hidden=true`, `display:none`, `visibility:hidden`). On top of that, `junk(n)` drops **page furniture by class/id/role** — related-post rails, share/follow bars, newsletter and subscribe prompts, ads, comment sections and the like (the `junkPatterns` list) — so such blocks are removed even when they sit inside the chosen `<article>`. A heading is synthesised from the item title when the page has no `<h1>`.

The reader subtree is wrapped in `container.NewThemeOverride` with a `scaledTheme` that enlarges every text size by **+25%** and sets a **generous line spacing** (`readerLineSpacing`) for a comfortable read; the cards' excerpt uses the same mechanism for ~+15% line-height only. Only those subtrees are affected — the rail and grid header keep the base type scale.

Headings are `Inline` in Fyne's RichText, so each must be followed by a block `RichTextStyleParagraph` break or the next paragraph flows onto its line. The in-code headings emit that break; the reader's synthesised **title heading** (prepended in `reader.segments` when the page has no `<h1>`, and on the feed-fallback path) adds the same `headBreak`, so there is always a line break after a heading.

## Images

Inline `<img>` are resolved against the page's final URL, fetched (http/https only, at most `maxImages = 60` per article — the const lives in `internal/reader`), scaled to ≤ `imageMaxPixel = 1400` px wide and cached as PNG. Fyne's `RichText` renders an image at **half** its pixel width and never scales it up, which is why 1400 px suits the 760 pt reader column. See [[Storage Format]] for the cache.

Images load **incrementally** so a picture-heavy page (e.g. a Vogue listicle with a dozen-plus large images) never blocks on the spinner. `htmlrt` does **not** download during conversion: the `ImageFunc` returns a faint placeholder URI immediately, and each image's segment + source is recorded in `Page.Images` (and returned by `Fragment`). `reader.Load` renders the text first, then `reader.Stream` downloads the real pictures one at a time on the background goroutine, setting `ref.seg.Source` and refreshing **only that image's block** (see below). Downloads are cached, so repeat/stacked images are cheap and duplicates are dropped in `htmlrt` (one segment per source). Leaving the reader cancels any images still loading (`App.readerCancel`, which cancels the context passed to `reader.Stream`, cleared in `showGrid`). Each download is still bounded by the HTTP client's per-request timeout; only the page fetch + conversion carry the 60 s wait.

> [!warning] Keep the reader scrollable: refresh one block, not the page
> Calling `Refresh()` on a single `RichText` re-wraps and re-lays-out **everything** it holds on the UI thread, so a one-RichText reader that refreshed per image starved scrolling on long, image-heavy pages (the downloads are already off-thread, but the UI thread was pinned re-laying-out the whole article). The reader is therefore **not** one big RichText: `reader.splitBlocks` turns the converted article into a **column of blocks**, and any top-level segment that contains an image (a bare `ImageSegment`, or a `ListSegment` whose items hold gallery images) becomes its own block. When an image arrives, `reader.Stream` sets its `Source` and calls `Refresh()` on **only that image's block** (via the injected `apply`, `fyne.Do` in the app), so the rest of the page never moves work to the UI thread. Images can be nested inside list items, so each `ImageRef` is mapped to its block by a recursive walk (`segmentHasImage`/`registerImages`). (This replaced an earlier whole-page refresh coalesced on a timer — per-block refresh is both cheaper and simpler.)

> [!note] Why a browser User-Agent
> `fetch.get` sends a desktop-browser `User-Agent` and `Accept`/`Accept-Language` headers. Many publishers (The Atlantic, philenews) sit behind Cloudflare, which **403s a bot-named UA** — so the reader's old self-identifying string made those pages fail to load and fall back to the feed's short copy. No personal data goes in the headers. See [[F22 Browser User-Agent for Cloudflare sites]].

## Related
- [[Architecture Overview]]
- [[ADR-002 Render article HTML as RichText]]
- [[Storage Format]]
