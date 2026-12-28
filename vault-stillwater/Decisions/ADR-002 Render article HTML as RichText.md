---
title: "ADR-002: Render article HTML as RichText"
tags:
  - decision
  - reader
status: accepted
date: 2026-12-17
supersedes: 
aliases:
  - ADR-002
---

# ADR-002: Render article HTML as RichText

## Status
**Accepted** and implemented in `internal/htmlrt` (`Convert`, `Fragment`, `Excerpt`) and the reader module `internal/reader` (`Load`/`Stream`, with `segments` doing the conversion-and-fallback); `internal/ui`'s `App.Open` drives it. (Originally the reader logic lived inline in `internal/ui/app.go` as `LoadArticle`; it was later extracted into `internal/reader` behind a `Fetcher` seam — the decision is unchanged.) The flow is drawn in [[Reading Flow]].

## Context

Clicking a card should open the full post in a calm, readable page — "the post's page fetched and its raw HTML rendered as rich text, ignoring JavaScript and anything that isn't plain HTML" (product spec). Options for "show a web article in a Fyne desktop app" range from embedding a browser engine to stripping to plain text. Constraints:

- Fyne has no first-class web view; its richest text primitive is `widget.RichText` (segments: text, headings, links, lists, quotes, code, images, separators).
- No JavaScript, no network beyond the fetch we control, no third-party HTML-to-anything dependency if the standard-library tokeniser plus `x/net/html` suffice.
- Must degrade gracefully: many pages are paywalled, JS-rendered, or unreachable; the feed already carries a copy of the post.

## Decision

Fetch the article page and transform its HTML into `RichText` segments ourselves, keeping document structure and dropping everything that isn't readable prose.

```mermaid
flowchart TD
    Fetch["fetch.Page(link)<br/>20s timeout, 5MB cap"] --> Pick["htmlrt.Convert:<br/>largest &lt;article&gt; / &lt;main&gt; / &lt;body&gt;"]
    Pick --> Walk["walk tree → segments<br/>drop script/style/iframe/svg/form/<br/>nav/aside/footer/hidden/chrome"]
    Walk --> Img["&lt;img&gt; → placeholder ImageSegment now;<br/>reader.Stream downloads later, ≤1400px, cache"]
    Img --> OK{"segments?"}
    OK -- yes --> Show["reader shows per-image blocks"]
    OK -- no / fetch failed --> FB["htmlrt.Fragment(item.Content)<br/>+ italic 'couldn't load the page' note"]
```

- The element allow/deny sets live in `htmlrt`'s `skipped` and `blocks` maps.
- Content picked as the largest `<article>`, else `<main>`, else `<body>` (with the top-level `<header>` dropped as site chrome).
- Links are kept only for `http(s)`/`mailto`; `javascript:` and `data:` URLs are dropped.
- The same pipeline produces the 80-word card excerpt (`Excerpt`) and renders feed-only HTML fallback (`Fragment`).

## Consequences

**Positive**
- Native Fyne rendering: consistent fonts, theme colours, selection and scrolling; no browser engine to ship or sandbox.
- No JavaScript execution and a strict element filter — no ads, popups, trackers, or layout chrome; a genuinely calm reading page.
- Pure, dependency-light, and testable: `htmlrt` is a pure function, exercised by the end-to-end `TestDemo` (asserts scripts/nav/hidden/footers are dropped).
- Robust: an unreachable or unreadable page falls back to the feed's own HTML with an honest note, so the reader never shows a blank.

**Negative**
- Not a faithful reproduction of the site's visual design — intentional, but some image-heavy or table-heavy pages lose layout.
- JS-rendered articles (content injected client-side) yield little; those fall back to the feed copy.
- The filter is heuristic; an unusual page can include boilerplate or miss a sidebar-as-article. Tuning lives in one place (`skipped`/`blocks`).
- `RichText` renders images at half their pixel width and never upscales, forcing the ≤1400 px download rule.

## Alternatives considered

| Option | Why not |
|---|---|
| Embed a browser/webview | Heavy dependency, security surface, breaks the "ignore JavaScript" spec and portability (OpenBSD, etc.) |
| Show the feed's HTML only | Many feeds carry truncated summaries; the full page is the point of the reader |
| Open in the system browser | That's the *Open in browser* button; the in-app reader is the calm default |
| Plain-text extraction (readability-style, no structure) | Loses headings, lists, code and images that the spec wants kept |

## Related
- [[Reading Flow]]
- [[Architecture Overview]]
