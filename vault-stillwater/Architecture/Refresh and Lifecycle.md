---
title: Refresh and Lifecycle
tags:
  - architecture
  - concurrency
created: 2026-12-17
---

# Refresh and Lifecycle

How Stillwater keeps feeds fresh without freezing, and how it decides which feeds show the blue ball. All of this hangs off Fyne's lifecycle callbacks and a few carefully-bounded goroutines. See [[New-items Baseline]] for the ball maths and [[Architecture Overview#Threading model]] for the threading rule.

## Lifecycle events

```mermaid
stateDiagram-v2
    [*] --> Launch
    Launch --> Foreground: New() sets Baseline = LastActive, then LastActive = now; Start() hooks events
    Foreground --> Background: OnExitedForeground → LastActive = now, Save
    Background --> Foreground: OnEnteredForeground → Baseline = LastActive, LastActive = now, Save, Reload, RefreshAll(false)
    Foreground --> Stopped: OnStopped → LastActive = now, Save
    Stopped --> [*]
```

`App.Baseline` captures "when you last looked" **before** `LastActive` is advanced to now, so a post first seen after the baseline is new. Because the baseline is re-read on every foreground event, bringing the window forward re-evaluates which feeds are new.

## Refresh scheduling

Two things trigger a refresh: the periodic ticker and lifecycle/user actions.

```mermaid
flowchart TD
    Tick["time.NewTicker(30m)<br/>(select loop, stopped on OnStopped)"] -->|fyne.Do| RA["RefreshAll(force=true)"]
    FG["OnEnteredForeground"] --> RAf["RefreshAll(force=false)"]
    Launch["Start()"] --> RA
    Btn["Refresh button / ⌘R"] --> RA
    RA --> Lock{"busy.TryLock()?"}
    RAf --> Lock
    Lock -- no --> Skip["return (a refresh is already running)"]
    Lock -- yes --> Pick["pick feeds (snapshot refresh.Targets):<br/>force → all;<br/>else LastFetch older than staleAfter (10m)"]
    Pick --> Sem["refresh.Run: fetch ≤4 at a time (semaphore)"]
    Sem --> Merge["per feed: FetchCond + (icon if missing)<br/>→ refresh.Result (Failed/Unchanged/Updated)"]
    Merge --> SaveUI["fyne.Do → applyRefresh each result;<br/>Save, Reload or buildRail"]
    SaveUI --> Unlock["busy.Unlock()"]
```

- `busy` is a `sync.Mutex`; `TryLock` means a second refresh started while one is running simply returns rather than piling up.
- `force=false` (foreground) only re-fetches feeds whose `LastFetch` is older than `staleAfter = 10m`; `force=true` (timer, launch, button, ⌘R) re-fetches all.
- The concurrent fetch pass lives in `internal/refresh`: `Run(ctx, Fetcher, []Target) []Result` runs each feed's fetch in its own goroutine, gated by a 4-slot semaphore (`maxConcurrent = 4`), each with a 30 s context timeout, and classifies the outcome (`Failed`/`Unchanged`/`Updated`) **without touching the store**. `App.RefreshAll` snapshots the `refresh.Target`s on the UI thread, runs `refresh.Run` off it, then folds each `refresh.Result` back on the UI goroutine with `applyRefresh`.
- After all feeds finish, one `Save` + a `Reload` (if the grid is showing) or `buildRail` (if the reader is open) updates the UI once.

> [!note] The periodic ticker (resolved)
> The periodic refresh once used `for range time.Tick(refreshEvery)` in a goroutine with no exit path, so the goroutine lived for the whole process. This was fixed in [[F13 macOS polish and lifecycle tidy]]: it now uses a `time.NewTicker` in a `select` loop that exits on `OnStopped` (via `stopTick`/`stopOnce`), so the ticker is stopped and the goroutine returns on shutdown.

## Merge and the new-items signal

`Feed.Merge(fetched, now)` folds freshly fetched items in by GUID: an existing GUID has its title/link/excerpt/content updated; a new GUID gets `FirstSeen = now` — and that timestamp is what drives the ball. Items are sorted newest-first and trimmed to `maxItemsPerFeed`. `HasNew(baseline)` then reports whether any unread item was first seen after both the baseline and the feed's `LastViewed`. The rail ball shows for `HasNew(baseline) || HasUnread()`, so a feed is marked while it has **any** unread post (new since your last visit, or still unread from before). Selecting a feed sets `LastViewed = now` (which clears the `HasNew` part), but the ball persists until the posts are actually read — opening a post sets `Read = true`, and `HasUnread` goes false once none remain.

## Related
- [[New-items Baseline]]
- [[Architecture Overview]]
- [[Storage Format]]
