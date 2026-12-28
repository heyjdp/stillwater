---
id: F22
title: Browser User-Agent for Cloudflare sites
aliases:
  - F22
tags:
  - fix
  - fetch
  - reader
severity: medium
status: done
phase: 6
area: fetch
review_finding:
files:
  - internal/fetch/fetch.go
  - internal/fetch/fetch_test.go
depends_on:
  - "[[F12 Run against real feeds]]"
created: 2026-12-17
---

# F22: Browser User-Agent for Cloudflare sites

## Problem
The Atlantic's reader pages opened with the italic **"Couldn't load the page (…: 403 Forbidden)"** note and fell back to the feed's short copy. Root cause: `fetch.get` sent `User-Agent: github.com/heyjdp/stillwater/0.1 (+desktop feed reader)`. The Atlantic (and philenews, and many other publishers) sit behind **Cloudflare**, which 403s requests whose UA names a bot. So the reader couldn't fetch pages the user can read in their own browser.

Reproduced from the build host:
- App UA → `HTTP/2 403`, `server: cloudflare`, body title *"Your access has been blocked – The Atlantic"*.
- (From this datacenter IP even a browser UA is 403'd — Cloudflare also blocks datacenter ranges. From the user's **residential** IP a browser UA passes where the bot UA does not, which is why the user sees philenews content but not Atlantic content.)

## Fix
`fetch.get` now sends an ordinary desktop-browser `User-Agent` (a macOS Safari string) plus the `Accept` and `Accept-Language` headers a browser sends (consts `userAgent`, `acceptHeader`, `acceptLangHeader` in `fetch.go`). Applies to every fetch (pages, images, feeds, icons), which also helps feed/discovery on Cloudflare-fronted sites.

No personal data goes in the headers (per the project's privacy rule). This drops the app's self-identification, a deliberate trade-off: a personal reader fetching pages the user can already view needs to look like the browser the user would use.

## Acceptance criteria
- [x] `get` sends a browser-like `User-Agent` and `Accept`/`Accept-Language` (covered by `TestGetSendsBrowserHeaders`)
- [x] No user/personal data in request headers
- [x] **Verified on the user's machine (2026-12-18)**: the Atlantic is *not* a UA/IP problem — see the resolution below. Resolved by the reader's full-text fallback rather than by getting the page.

## Resolution — the Atlantic is a TLS-fingerprint block, not a paywall (2026-12-18)
Reproduced with `curl` from the user's **residential** IP, sending the app's *exact* browser headers:
- The Atlantic **feed** (`/feed/all/`) → `200`, and its `<content:encoded>` carries the **full article** (7–15k chars each, 11–24 `<p>`, no images).
- An Atlantic **article page** → `403`, body title *"Your access has been blocked"*, `cloudflare` markers.

So headers are not the issue: Cloudflare is fingerprinting the TLS/HTTP-2 client (JA3), which Go's `net/http` (and `curl`) can't disguise. Only a real browser engine or a TLS-impersonating client (utls / `bogdanfinn/tls-client`) would pass — a brittle arms-race dependency, not worth adding for a calm reader.

**Because the feed already has the whole article**, the fix is to show it cleanly: the reader now renders the full feed text with **no error note** when it's a complete article — `App.LoadArticle` switches on `htmlrt.WordCount(it.Content) >= fullArticleWords` (150). A short teaser or empty content gets a quiet `readerNote` pointing at **Open in browser**. Tests: `ui.TestReaderFullTextFeedHasNoNote`, `ui.TestReaderThinFeedShowsNote`, `ui.TestReaderEmptyContentShowsNote`, `htmlrt.TestWordCount`. The browser-UA change here still stands and still helps the many Cloudflare sites that only check headers.

## Notes
- If a site serves only a teaser *and* blocks the page, the reader shows the teaser with a calm one-line pointer to the always-present **Open in browser** button (never the old technical 403 note).
- Keep the UA string roughly current; a very old browser version can itself trip heuristics.

## Related
- [[Reading Flow]] · [[F12 Run against real feeds]] · [[F21 Reading comfort and clean reader]] · [[Roadmap]]
