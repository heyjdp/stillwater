---
title: Storage Format
tags:
  - architecture
  - storage
created: 2026-12-17
---

# Storage Format

Stillwater keeps two kinds of data on disk, and treats them very differently: **state** (what you subscribe to and what you've read) is precious and persisted carefully; **cache** (downloaded icons and images) is disposable.

```mermaid
flowchart LR
    subgraph State["State — Fyne app storage root"]
        direction TB
        sj["state.json<br/>feeds, items, opens, last_active<br/>(atomic write, 0600)"]
    end
    subgraph Config["Config — os.UserConfigDir()/stillwater"]
        direction TB
        fj["feeds.json<br/>subscriptions only<br/>(portable, for dotfiles)"]
    end
    subgraph Cache["Cache — os.UserCacheDir()/stillwater"]
        direction TB
        icons["icons/&lt;hash&gt;.png|.svg"]
        images["images/&lt;hash&gt;.png"]
    end
    App[App] --> State
    App --> Config
    App --> Cache
    note["Deleting the cache loses nothing;<br/>icons/images are re-fetched."]:::n -.-> Cache
    classDef n fill:#0090ff22,stroke:#0090ff;
```

On macOS the state root is `~/Library/Application Support/fyne/io.github.heyjdp.stillwater/`; the cache is `~/Library/Caches/stillwater/`.

## `state.json`

One JSON document, marshalled from `store.Store`:

```json
{
  "feeds": [
    {
      "url": "https://example.com/feed.xml",
      "site_url": "https://example.com/",
      "title": "Example",
      "category": "Tech",
      "icon_file": "/…/Caches/stillwater/icons/ab12cd34.png",
      "added":       "2026-12-01T09:00:00Z",
      "last_viewed": "2026-12-16T18:20:00Z",
      "last_fetch":  "2026-12-17T08:00:00Z",
      "items": [
        {
          "guid": "https://example.com/posts/1",
          "title": "Hello",
          "link": "https://example.com/posts/1",
          "published":  "2026-12-17T07:55:00Z",
          "first_seen": "2026-12-17T08:00:00Z",
          "excerpt": "First 80 words…",
          "content": "<p>feed's own HTML, kept as reader fallback</p>",
          "read": false
        }
      ]
    }
  ],
  "opens": [ { "feed": "https://example.com/feed.xml", "at": "2026-12-16T18:20:05Z" } ],
  "last_active": "2026-12-17T08:00:00Z"
}
```

- Each `Item.Feed` back-pointer is not serialised (`json:"-"`); `Load` re-links items to their feed after unmarshal.
- `icon_file` stores an **absolute path** into the cache; `FeedIcon` falls back to a coloured letter tile when the file is gone.
- Bounds keep the file from growing without limit: `maxItemsPerFeed = 200` per feed (oldest trimmed after merge), `maxOpenEvents = 2000` (oldest dropped), and the "All feeds" view shows at most 500 items.

## Atomic write

`Save` marshals, `MkdirAll(dir, 0750)`, writes `state.json.tmp` (`0600`), then `os.Rename` over `state.json`. The rename is atomic on a single filesystem, so a crash mid-write never leaves a half-written state file.

```mermaid
sequenceDiagram
    participant S as Store.Save
    participant FS as filesystem
    S->>FS: MkdirAll(dir, 0750)
    S->>FS: WriteFile(state.json.tmp, 0600)
    S->>FS: Rename(state.json.tmp → state.json)
    Note over FS: rename is atomic; readers see old or new, never partial
```

> [!note] Why 0600
> `state.json` records which sites a person follows and what they've read. That is private, so the file is owner-only. The icon/image cache is not sensitive, but is written with the same tight modes for simplicity.

## Portable feeds file (`feeds.json`)

A third file holds **only the subscriptions**, for version control and moving between machines ([[F19 Portable feeds export]]). It lives in the OS config directory (`os.UserConfigDir()/stillwater/feeds.json`, e.g. `~/.config/stillwater/feeds.json`) — deliberately separate from `state.json`, so a dotfiles repo carries the clean feed list, not the reading history or cache.

```json
{
  "version": 1,
  "feeds": [
    { "url": "https://example.com/feed.xml", "site_url": "https://example.com/", "title": "Example", "category": "Tech" }
  ]
}
```

- **Order is deterministic** (category A–Z with Uncategorised last, then title, then URL), independent of the learned rail order, so git diffs reflect real changes, not re-ranking. Written indented via `WriteSubscriptions` (atomic, `0600`).
- **Rewritten** by the UI (`syncFeedsFile`) whenever the subscription set changes and on `Start`.
- **Imported additively** at launch (`ImportSubscriptions`): feeds matched by URL are added if missing; existing feeds are never changed or removed, so a hand-edit or a dotfiles copy augments rather than clobbers. Items and icons are filled in by the next refresh.
- The exact shape is pinned by `ExampleStore_Subscriptions`.

## Cache keys

The cache layout, naming and scaling are owned by `internal/cache` (a `*cache.Cache`); `fetch` writes icons/images through it and `reader` takes its placeholder from it. `cache.hashOf` is `sha256(url)` truncated to 8 bytes, hex-encoded — a short, stable, filesystem-safe name (16 hex chars, so it never collides with the reserved `_placeholder.png`). Icons key on the site host; images key on the image URL, so an image fetched once is reused (`cache.ImagePath` reports a hit, and `fetch.Image` returns early). SHA-256 is used over SHA-1 only to avoid a needless weak-hash finding; the hash is **not** security-relevant.

## Related
- [[Architecture Overview]]
- [[Refresh and Lifecycle]]
- [[F03 Idiomatic cleanups]]
