# Stillwater — a calm feed reader
## Design Document v0.1

---

## Overview

Stillwater is a cross-platform desktop feed reader built with [Fyne](https://fyne.io/). It reads RSS, Atom and JSON feeds and presents them as a quiet **icon rail + card grid**, not the classic three-panel reader. The design goal is calm: no badges with counts, no attention-grabbing colour beyond a single blue "new items" ball. (The grid header does show a muted "N unread" line for the current view — plain text, not a badge.)

Target platforms: **macOS, Linux, Windows** (developed on macOS; CI tests and builds all three).

---

## Architecture

Stillwater follows the layered layout in the project's `CLAUDE.md`: a thin entry point wires concrete packages that each own one responsibility.

```
┌──────────────────────────────────────────┐
│  cmd/stillwater     entry point: wire & run │
├──────────────────────────────────────────┤
│  internal/ui        App coordinator;        │  Interface layer (Fyne)
│                     rail.go, grid.go,       │
│                     reader placement,       │
│                     add dialog, menu        │
│  internal/reader    reader view: Load/Stream│  View modules behind small
│  internal/refresh   refresh pass: Run→[]res │  interfaces (reader/refresh
│  internal/subscribe URL → subscription: Do  │  take a Fetcher; tested with
│  internal/feedsfile portable feeds.json      │  fakes, no window)
├──────────────────────────────────────────┤
│  internal/fetch     feed & icon discovery,  │  Infrastructure (network, disk)
│                     article and image I/O   │
│  internal/cache     on-disk icon/image cache│  (layout, hash naming, scale)
│  internal/htmlrt    HTML → RichText, excerpt│  Pure transformation
├──────────────────────────────────────────┤
│  internal/store     data model, ranking,    │  Domain (pure Go, no deps)
│                     "new" logic, JSON persist│
└──────────────────────────────────────────┘
```

- `internal/store` is pure Go with no Fyne or network dependency, and is the most heavily tested package. It is **not goroutine-safe** by design (see Threading).
- `internal/htmlrt` is a pure function of its input: HTML in, Fyne `RichText` segments out. It has no I/O.
- `internal/fetch` owns every network call; the on-disk cache of icons and images is a separate module, `internal/cache` (layout, content-addressed naming, scale-on-write, the placeholder), which `fetch` writes through and `reader` shares.
- `internal/reader`, `internal/refresh`, `internal/subscribe` and `internal/feedsfile` are deep modules carved out of the UI, each behind a small interface. `reader`, `refresh` and `subscribe` accept a consumer-defined `Fetcher` interface (satisfied by `*fetch.Client`), so they are tested with in-memory fakes and no window; `refresh` and `subscribe` return results and perform no store side-effects.
- `internal/ui` is the only package that touches Fyne, and the only one that mutates the store. Within it, `rail.go` (the icon rail) and `grid.go` (the card grid) are modules the `App` coordinator drives through callbacks.

---

## Data model and persistence

The store holds `Feed`s, each with its `Item`s, plus a log of `OpenEvent`s and a `LastActive` timestamp. It is persisted as a single `state.json` under Fyne's per-app storage root, written atomically (temp file + rename) with `0600` permissions — it records what a person reads, so it is kept private to the user.

Downloaded icons and images are **cache, not state**: they live under the OS cache directory (`os.UserCacheDir()/stillwater/{icons,images}`), named by a hash of the source URL, and can be deleted at any time without data loss.

A third file, **`feeds.json`**, is a portable, version-control-friendly export of just the subscriptions (per feed: `url`, `site_url`, `title`, `category` — no items, history or machine-local paths), written in a stable order to the OS config directory (`os.UserConfigDir()/stillwater/feeds.json`, e.g. `~/.config/stillwater/feeds.json`). It is rewritten whenever the subscription set changes and imported **additively** at launch (it adds feeds the store lacks, matched by URL, and never removes one), so dropping it on a new machine recreates the subscriptions. It is deliberately separate from `state.json` so a dotfiles repo carries the clean feed list, not the reading history or cache.

---

## Ranking

Within a category, feeds are ordered by how likely the user is to read them next. The score of a feed is

```
score = Σ 0.5 ^ (age / 14 days)   over the feed's open events
      + 1 · 0.5 ^ (age / 3 days)  a fading boost for newly added feeds
```

Opening a post records an `OpenEvent` for its feed; recent opens count for more, halving every 14 days. A newly added feed gets a head start that halves every 3 days, so it is visible before the user has opened anything from it. Ties break alphabetically. The tunables live at the top of `internal/store/store.go`.

---

## New-items ball

`App.Baseline` is set to the store's `LastActive` at launch and on each foreground event, before `LastActive` is advanced to now. A feed shows the ball when it has an unread item whose `FirstSeen` is after both the baseline and the last time the user selected that feed — so the ball marks "arrived since you last looked" and clears when the feed is opened. `FirstSeen` is set by `Feed.Merge` when a GUID is seen for the first time.

---

## Reader

The reader fetches the post's page (20 s timeout, 5 MB cap) and renders its raw HTML, ignoring JavaScript. `htmlrt.Convert` keeps document structure — headings, paragraphs, emphasis, links, lists, quotes, code, images, rules — and drops script, style, noscript, template, iframe, object, embed, svg, math, canvas, form controls, audio/video, nav, aside, footer, dialog, hidden elements, and the top-level `<header>` when it falls back to `<body>`. It renders the largest `<article>`, else `<main>`, else `<body>`. If the page can't be fetched it falls back to the feed's own copy of the post.

Inline images are downloaded, scaled to ≤1400 px wide (Fyne's `RichText` renders images at half their pixel width and does not shrink them) and cached as PNG.

---

## Threading

Fyne requires all widget creation and mutation on the main (UI) goroutine, and the store is not goroutine-safe. The rule throughout: network work runs in background goroutines, and **every store mutation and widget update is dispatched back to the UI goroutine with `fyne.Do(...)`**. Periodic and on-demand refreshes are guarded by a `TryLock` so only one refresh runs at a time, and feeds are fetched at most four at a time with a semaphore.

---

## Packaging and release

`make package-mac` builds an ad-hoc-signed `Stillwater.app` using only tools that ship with macOS; `make package-linux` builds an `x86_64` AppImage with a SHA-pinned `appimagetool`. Both embed the version via `-ldflags -X main.version`. CI (`.github/workflows/ci.yml`) runs lint, workflow-lint, race tests on three OSes, `govulncheck`, and native cgo builds; a `v*` tag additionally packages macOS and Linux and publishes a GitHub release whose notes come from the matching `CHANGELOG.md` section.
