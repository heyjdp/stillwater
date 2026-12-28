---
id: F19
title: Portable feeds export
aliases:
  - F19
tags:
  - fix
  - storage
severity: medium
status: done
phase: 5
area: storage
review_finding: 
files:
  - internal/store/store.go
  - internal/store/store_test.go
  - internal/ui/app.go
  - cmd/stillwater/main.go
created: 2026-12-17
---

# F19: Portable feeds export

## Problem
The only persisted file was `state.json` under Fyne's app-storage root — full of cached items, open history, timestamps and absolute icon paths. There was no clean, portable copy of *just the subscriptions* to commit to a dotfiles repo or carry to a new machine.

## Impact
No supported way to export/recreate the built-up feed list; the full state file is unsuitable for version control (large, noisy diffs, machine-specific).

## Fix (as shipped)
A separate, diff-stable **`feeds.json`** in the OS config directory (`os.UserConfigDir()/stillwater/feeds.json`, e.g. `~/.config/stillwater/feeds.json`):

- Store API: `Subscriptions` (deterministic order: category A–Z, Uncategorised last, then title, then URL), `ImportSubscriptions` (additive — adds by URL, never changes or removes), `ReadSubscriptions` (missing file = empty, no error), `WriteSubscriptions` (indented JSON, atomic, `0600`). A shared `writeFileAtomic` now backs both this and `Store.Save`.
- `cmd/stillwater/main.go` imports it additively at launch (saving state if anything was added); `internal/ui` rewrites it via `App.FeedsFile`/`syncFeedsFile` when a feed is added and on `Start`.
- Holds only `url`, `site_url`, `title`, `category` per feed — no items, history or paths. Separate from `state.json`, which stays Fyne-managed and local.

```mermaid
flowchart LR
    subgraph New machine
        DF["feeds.json from dotfiles"] -->|ReadSubscriptions| Imp["ImportSubscriptions (additive)"]
        Imp --> St["store + state.json"]
        St --> Refresh["RefreshAll fetches posts + icons"]
    end
    subgraph Daily use
        Add["Add a feed"] --> Sync["syncFeedsFile → WriteSubscriptions"]
        Sync --> DF
    end
```

## Acceptance criteria
- [x] Round-trip: `Subscriptions` → `WriteSubscriptions` → `ReadSubscriptions` → `ImportSubscriptions` recreates feeds with fields intact (`TestSubscriptionsRoundTrip`)
- [x] Import is additive: no duplicates, no overwrite, blank URLs skipped (`TestImportSubscriptionsIsAdditive`)
- [x] A missing file is empty, not an error (`TestReadSubscriptionsMissingIsEmpty`)
- [x] File shape pinned by `ExampleStore_Subscriptions`
- [x] `make check` green (lint G304 exclusion extended to `internal/store/` — the path is the app's own config file)

## Outcome
Shipped. Tests are hermetic (temp dirs); the UI does no file I/O in tests because `FeedsFile` defaults to empty.

## Related
- [[Storage Format]] · [[F14 Feed management]] · [[Roadmap]]
