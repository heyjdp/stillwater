---
title: Architecture Overview
tags:
  - architecture
created: 2026-12-17
---

# Architecture Overview

Stillwater follows the layered layout from the project's `CLAUDE.md`: a thin Fyne interface layer over pure transformation and infrastructure packages, over a dependency-free domain. Package boundaries are enforced with `internal/`, and the entry point is a thin `cmd/stillwater/main.go`.

## Layers

```mermaid
graph TD
    subgraph Interface["Interface layer (Fyne)"]
        main["cmd/stillwater/main.go<br/>slog, Fyne bootstrap, theme, wiring"]
        ui["internal/ui<br/>App coordinator; rail.go, grid.go,<br/>reader placement, add dialog, menu, theme"]
    end
    subgraph Modules["View modules (small interfaces, tested with fakes)"]
        reader["internal/reader<br/>reader view: Load / Stream<br/>(Fetcher seam)"]
        refresh["internal/refresh<br/>refresh pass: Run to per-feed results<br/>(Fetcher seam)"]
        subscribe["internal/subscribe<br/>URL to subscription: Do<br/>(Fetcher seam)"]
        feedsfile["internal/feedsfile<br/>portable feeds.json:<br/>DefaultPath / LoadInto / Save"]
    end
    subgraph Transform["Pure transformation"]
        htmlrt["internal/htmlrt<br/>HTML to RichText segments,<br/>80-word excerpt"]
    end
    subgraph Infra["Infrastructure (network, disk)"]
        fetch["internal/fetch<br/>feed discovery and fetch,<br/>icon and image download"]
        cache["internal/cache<br/>icon/image cache: layout,<br/>hash naming, scale, placeholder"]
        gofeed[(mmcdole/gofeed)]
        net[(x/net/html)]
        img[(x/image, fyne-io/image/ico)]
        httpc[(net/http)]
        fs[(filesystem cache)]
    end
    subgraph Domain["Domain (pure Go, no deps)"]
        store["internal/store<br/>Feed, Item, OpenEvent;<br/>ranking, new logic, JSON persistence"]
    end

    main --> ui
    main --> feedsfile
    ui --> reader
    ui --> refresh
    ui --> subscribe
    ui --> feedsfile
    ui --> fetch
    ui --> htmlrt
    ui --> store
    reader --> htmlrt
    reader --> store
    reader --> cache
    refresh --> store
    subscribe --> store
    feedsfile --> store
    fetch --> htmlrt
    fetch --> store
    fetch --> cache
    fetch --> gofeed
    fetch --> net
    fetch --> img
    fetch --> httpc
    cache --> img
    cache --> fs
    htmlrt --> net
```

> [!note] Dependency direction
> `internal/store` imports nothing from the project and no third-party library — it is plain Go and the most heavily tested package. `internal/htmlrt` is a pure function of its input (HTML in, segments out) with no I/O. `internal/ui` is the only package that touches Fyne and the only one that mutates the store.

## Packages

| Package | Responsibility | Key files |
|---|---|---|
| `cmd/stillwater` | Set up `slog`, create the Fyne app and window, apply `ui.Theme`, load the store, wire the client, run. `version` is set via `-ldflags`; `run() error` keeps `main` testable | `main.go` |
| `internal/store` | `Feed`/`Item`/`OpenEvent` model, JSON persistence (`state.json`, atomic write, `0600`), behavioural ranking (`Score`, `Ordered`), new-item logic (`Merge` sets `FirstSeen`; `HasNew`, `HasUnread`), category grouping. Not goroutine-safe by design | `store.go` |
| `internal/fetch` | HTTP client (20 s timeout, 5 MB page cap), feed discovery (`Discover`), icon discovery and download (`IconCandidates`, `Icon`), article page fetch (`Page`) and inline image download (`Image`). Writes icons/images **through `internal/cache`**; `Cache()` exposes it | `fetch.go` |
| `internal/cache` | The on-disk icon/image cache: the `icons/`+`images/` layout, content-addressed naming (`hashOf`), scale-on-write (`shrink`/`writePNG`), read-through (`ImagePath`), `0o750` creation, and the shared image-loading `Placeholder`. Fyne-free | `cache.go` |
| `internal/htmlrt` | Parse HTML and emit Fyne `RichText` segments (`Convert` for pages, `Fragment` for feed HTML), and the first-N-words `Excerpt` (80 words). Keeps document structure, drops chrome/scripts/embeds | `htmlrt.go` |
| `internal/reader` | Build and stream the reader view behind `Load`/`Stream`: fetch+convert the article, fall back to the feed copy, lay it out into per-image RichText blocks, stream images one at a time. Takes a `Fetcher` interface and a `*cache.Cache` (for the placeholder) | `reader.go` |
| `internal/refresh` | The refresh pass: `Run(ctx, Fetcher, []Target) []Result` fetches feeds concurrently and classifies each as Failed/Unchanged/Updated, with no store side-effects (the UI applies the results) | `refresh.go` |
| `internal/subscribe` | Turn a typed URL into a ready-to-add subscription: `Do` discovers the feed and its first items, fetches the icon, sets the category, with no side-effects | `subscribe.go` |
| `internal/feedsfile` | The portable `feeds.json`: `DefaultPath`, additive `LoadInto` at launch, `Save` on change — the one home for the Feeds file over the store's subscription primitives | `feedsfile.go` |
| `internal/ui` | The `App` coordinator (`Reload`, add-feed dialog, refresh orchestration, lifecycle, macOS main menu, reader placement) plus view modules — `rail.go` (the icon rail + drag), `grid.go` (the card grid, keyboard nav, unread filter, card template) and `selection.go` (the `{all\|feed\|category}` selection + its store-query mapping) — the Material 3 theme and small custom widgets | `app.go`, `grid.go`, `rail.go`, `selection.go`, `widgets.go`, `theme.go`, `fonts/`, `demo_test.go` |

## Threading model

Fyne requires all widget creation and mutation on the UI goroutine, and the store is **not goroutine-safe**. The rule throughout: network work runs in background goroutines, and every store mutation and widget update is dispatched back with `fyne.Do(...)`.

```mermaid
sequenceDiagram
    participant UI as UI goroutine
    participant G as background goroutine
    participant Net as network/disk
    UI->>G: go func() (RefreshAll / AddFeed / Open)
    G->>Net: fetch feed / page / icon / image
    Net-->>G: bytes (or error)
    G->>UI: fyne.Do(func(){ store mutate + widget update })
    UI->>UI: Reload() / Refresh()
```

`RefreshAll` guards against overlap with a `TryLock` and fetches at most four feeds at a time with a semaphore. See [[Refresh and Lifecycle]].

## Dependencies

| Module | Purpose | CGO |
|---|---|---|
| `fyne.io/fyne/v2` v2.8.5 | GUI | **yes** (desktop driver uses go-gl/glfw) |
| `github.com/mmcdole/gofeed` v1.7.0 | RSS/Atom/JSON feed parsing | no |
| `golang.org/x/net/html` | HTML tokeniser/parser | no |
| `golang.org/x/image` | Image scaling, WebP decoding | no |
| `github.com/fyne-io/image/ico` | `favicon.ico` decoding | no |

Because Fyne's desktop driver needs CGO, CI builds natively on Linux, macOS and Windows runners with cgo enabled. See [[F07 Multi-OS CI pipeline]].

## Related
- [[Reading Flow]]
- [[Storage Format]]
- [[Refresh and Lifecycle]]
