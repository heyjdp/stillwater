---
id: F21
title: Reading comfort and clean reader
aliases:
  - F21
tags:
  - fix
  - ui
  - htmlrt
severity: low
status: done
phase: 5
area: ui
review_finding: 
files:
  - internal/ui/theme.go
  - internal/ui/app.go
  - internal/htmlrt/htmlrt.go
  - internal/htmlrt/htmlrt_test.go
created: 2026-12-17
---

# F21: Reading comfort and clean reader

Presentation polish after reading real pages on macOS.

## Changes (as shipped)

1. **Card body line-height +15%.** The excerpt `RichText` is wrapped in `container.NewThemeOverride` with a `scaledTheme` that raises `SizeNameLineSpacing` (base 4 → 7).
2. **Tighter cards.** `cardH` 470 → 340 so a full 80-word excerpt about fills the card instead of leaving a large blank below. Still a uniform `GridWrap`, so every box in a row is the same size (the explicit constraint); the trade-off is that short posts keep a small bottom margin — true per-row masonry would mean giving up GridWrap's virtualisation and fighting wrapped-text `MinSize`, not worth it here.
3. **Reader +25% text, generous line-height.** The reader article subtree is wrapped in `NewThemeOverride` with a `scaledTheme{textScale: 1.25, lineSpacing: 16}`, scaling `Text`, `Heading`, `SubHeading`, `Caption` (and the card sizes) and widening line spacing for comfort. The toolbar and rail keep the base scale.
4. **Cleaner reader.** `htmlrt.junk(n)` drops page furniture by `class`/`id`/`role`/`aria-label`/`data-*` — related-post rails, share/follow bars, newsletter & subscribe prompts, ads, comment sections, breadcrumbs, pagination, cookie/consent banners, and ARIA `complementary`/`contentinfo`/`navigation` — even when nested inside the chosen `<article>`. Patterns are kept specific (e.g. `comment-`, not `comment`, to spare "commentary").

```mermaid
flowchart LR
    El["element in article"] --> S{"skipped tag<br/>or hidden?"}
    S -- yes --> Drop["drop subtree"]
    S -- no --> J{"junk(class/id/role)?"}
    J -- yes --> Drop
    J -- no --> Keep["render"]
```

## Why `scaledTheme` not a bigger base theme
The base type scale must stay put for the rail and grid header; only the two reading surfaces should grow. `container.NewThemeOverride` scopes a theme to one subtree, and `scaledTheme` delegates everything to the app `Theme` except the text sizes and line spacing it multiplies/sets. Fyne's `Entry`/`RichText` honour `SizeNameLineSpacing` between every rendered row, so raising it is the line-height lever.

## Tests
- `htmlrt`: `TestConvertDropsJunkSections` (related/comments/newsletter/social/complementary dropped, real paragraphs kept); existing `TestConvert` still green.

## Acceptance criteria
- [x] Card body and reader have visibly more line spacing
- [x] Reader text ~25% larger across headings and body
- [x] Cards pack tighter with equal-sized boxes per row; full 80-word excerpt still shows
- [x] Related/share/newsletter/ad/comment blocks no longer appear in the reader
- [x] `make check` green (lint, race tests, vuln); screenshots regenerated

## Follow-up (same day)
- **Line break after every heading.** Fyne headings are `Inline`; the in-code headings already appended a `RichTextStyleParagraph` break, but the reader's synthesised title heading (in `LoadArticle`, no-`<h1>` and feed-fallback paths) did not, so the first paragraph ran onto the title's line. Added the same `headBreak` to both paths.
- **More line-height.** `readerLineSpacing` raised 9 → 16 after the first pass still read too tight.
- **The Register related-rail.** Real-world check: Register articles embed a related-article `<ul>` (`class="... articlesByTag toplist ..."`) at the top of `.bodytext`, *inside* the chosen `<article>`, so it rendered as bullet cruft above the story. Added `toplist`, `articlesbytag`, `articles-by-tag` to `junkPatterns`; covered by `TestConvertDropsRegisterToplist`. A reminder that `junkPatterns` is tuned per real site as pages turn up (part of [[F12 Run against real feeds]]).
- **tagDiv "Newspaper" theme (philenews).** `en.philenews.com` is a WordPress site on the tagDiv *Newspaper* theme and builds the whole page from `<div>`s — no semantic `<article>`/`<main>`/`<header>`/`<footer>`. The reader fell back to `<body>` and rendered the theme header (menus, weather, logo, search) and footer, plus a **sticky sidebar** of "Relevant News"/"Latest News" post-list widgets and pagebuilder promos (newsletter CTA, "follow us on Google News"). The body lives in `tdb_single_content`, which sits in a `td-pb-span4` column *alongside* a second `td-pb-span4 td-is-sticky` sidebar column — so the narrow-column width is **not** a safe discriminator (dropping `td-pb-span4` nuked the body). Added class rules: `td-header`, `td-footer`, `td-menu-`, `mobile-menu`, `tdb_header`, `single_categories`, `single_tags`, `td-a-ad`, `inline_ad`, `td_flex_block`, `td-is-sticky`, `tdm_block_button`, `tdm_block_inline_text`. The single-post title, featured image and content are deliberately left untouched. Covered by `TestConvertDropsTagDivChrome`. Verified against a real archived article (378 KB) pulled via the Wayback Machine, since the live site is Cloudflare-challenged from the build host.
- **Duplicate hero images (dynomight).** `dynomight.net` stacks five identical `<img class="hero-img" src=...>` in a `.hero-container` (a CSS cross-fade effect), so the reader showed the headline image five times. Added image de-duplication in `htmlrt`: `conv.seen` tracks resolved image sources and a repeat `src` is skipped (distinct images are unaffected). Covered by `TestConvertDedupesRepeatedImages`. The `seen` map is per top-level `conv`, so list-item sub-conversions dedupe independently — fine, since stacked heroes are never inside lists.

## Related
- [[Reading Flow]] · [[ADR-002 Render article HTML as RichText]] · [[F20 Cosmetic UI tweaks]] · [[Roadmap]]
