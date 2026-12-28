---
id: F17
title: Conditional GET and per-feed errors
aliases:
  - F17
tags:
  - fix
  - fetch
severity: medium
status: done
phase: 6
area: fetch
review_finding: 
files:
  - internal/fetch/fetch.go
  - internal/store/store.go
  - internal/ui/app.go
depends_on:
  - "[[F12 Run against real feeds]]"
created: 2026-12-17
---

# F17: Conditional GET and per-feed errors

## Problem
Every refresh re-downloads each feed in full, ignoring `ETag`/`Last-Modified`, and a feed that fails to fetch leaves no visible state — the error is dropped on the floor (`RefreshAll` only merges on success).

## Impact
Wasteful bandwidth and unkind to servers; a persistently-broken feed looks merely empty, with no hint why.

## Fix
- Store each feed's `ETag`/`Last-Modified`; send `If-None-Match`/`If-Modified-Since`; treat `304 Not Modified` as "no change" (and skip re-parsing).
- Record a per-feed last error + last-success time; surface it quietly in the UI (e.g. a muted marker on the rail tile and a line in the header).

## Acceptance criteria
- [x] A `304` skips the parse/merge and is counted as a successful refresh
- [x] A failing feed shows an unobtrusive error state and recovers on success
- [x] Conditional-GET logic covered by tests against a fake server

## Done (2026-12-18)
- **Conditional GET**: `Feed.ETag`/`Feed.LastModified` persist (`store.go`). `fetch.FetchCond(ctx, url, etag, lastMod)` sends `If-None-Match`/`If-Modified-Since`; a `304` returns `notModified=true` with no items (validators echoed), a `200` returns items + fresh validators. (`FetchCond` is now the only download entry point; the old unconditional `Fetch` shim was removed once it had no callers — pass `"", ""` for an unconditional GET.) `RefreshAll` passes each feed's stored validators and, on `304`, just bumps `LastFetch` (no parse/merge). Header-setting factored into `setBrowserHeaders`. Test: `fetch.TestFetchCondConditionalGET`.
- **Per-feed error**: transient `Feed.LastError`/`LastErrorAt` (`json:"-"`), set on a failed fetch and cleared on success/304. Surfaced calmly (no alarm colour, per the palette rule): a muted dot on the rail icon's **bottom-right** corner (`errorMark`, via the generalised `ballLayout{bottom}`; the blue unread ball stays top-right), plus a "· couldn't refresh" suffix in the grid header when that feed is selected.

## Related
- [[Refresh and Lifecycle]] · [[Storage Format]] · [[Roadmap]]
