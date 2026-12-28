# Stillwater

Stillwater is a calm desktop feed reader: one person follows websites and reads their posts in a quiet icon rail and card grid.

## Subscriptions

**Feed**:
One subscription — a website's RSS, Atom or JSON feed, with its cached posts, its category, its site icon and the history Stillwater keeps about it.
_Avoid_: channel, source, subscription (in code; "subscribe" as a verb is fine)

**Item**:
One post from a feed: its title, link, timestamps, the card excerpt and the feed's own copy of its HTML.
_Avoid_: entry, article (reserve "article" for the fetched web page shown in the reader), story

**Subscribe**:
Turning a URL the user typed into a Feed: discover the feed and its first posts, fetch the site icon, set the chosen category. It produces the Feed; adding it to the store is a separate step.
_Avoid_: add (as the concept name; "Add feed" is fine as the button), import (reserve for OPML / the Feeds file)

**Category**:
The named group a feed belongs to in the rail. A feed with no category is shown under **Uncategorised**, which always sorts last.
_Avoid_: folder, tag, group (in user-facing text; `Group` is the internal rail-section type)

## The window

**Rail**:
The two-icon-wide column on the left: "All feeds" and **+** on top, then one section per category, each a grid of feed icons.
_Avoid_: sidebar, panel, navigation

**Card**:
One post in the grid: site icon, site name, age, title, and the first 80 words of the post followed by an ellipsis.
_Avoid_: tile (reserve "tile" for the letter fallback icon), cell, item (that is the data)

**Reader**:
The full-post view opened by clicking a card: the post's web page fetched and its HTML rendered as rich text. Back, Esc or Backspace returns to the grid.
_Avoid_: detail view, article view (as a UI name), webview (nothing is a browser engine)

**New-items ball**:
The single small blue ball on a feed's icon that marks a feed with **unread** posts — those new since the baseline, or any still unread from before. It is the only attention colour in the app, and it clears as the posts are read (opened), not merely by selecting the feed. (Distinct from the muted "N unread" text in the grid header, which counts the current view's unread items.)
_Avoid_: badge, notification (for the ball)

**Selection**:
What the grid is currently showing: **all feeds**, **one feed**, or **one category**. These three are mutually exclusive, and a category selection falls back to all feeds if its last feed is moved or removed. The selection determines the grid's posts, its title, and whether a per-feed refresh error is noted.
_Avoid_: filter (that is the unread-only toggle), tab, mode

## How it decides

**Baseline**:
The moment "since you last looked" is measured from: the store's `LastActive` as it was at launch or at the last foreground event. A post first seen after the baseline (and after the feed was last viewed) is new.
_Avoid_: last seen, checkpoint, since

**Open event**:
A record that the user opened a post from a feed, at a time. Open events are the only input to ranking.
_Avoid_: click, visit, view

**Score / Ranking**:
How feeds are ordered within a category: a sum over the feed's open events that decays with age (halving every 14 days), plus a fading boost for newly added feeds (halving every 3 days). Higher scores sort first; ties go alphabetical.
_Avoid_: weight, priority, relevance

**Excerpt**:
The first 80 visible words of a post's HTML, with an ellipsis if anything was cut; shown on the card.
_Avoid_: summary, preview, snippet, description

**Refresh pass**:
One sweep that re-fetches the stale (or all, when forced) feeds at once, each a conditional GET that comes back as one of three outcomes — failed, unchanged (`304`), or updated with new posts. The pass only reports the outcomes; the app applies them to the feeds. Runs on launch, on a timer, and on ⌘R.
_Avoid_: sync, poll, update (as the noun), fetch (that is one request)

## Portable export

**Feeds file**:
The small, version-control-friendly `feeds.json` in the OS config directory (`~/.config/stillwater/feeds.json` on Linux) holding only the subscriptions — `url`, `site_url`, `title`, `category` per feed — in a stable order. Rewritten when the subscription set changes; imported additively at launch. Meant for a dotfiles repo and for recreating subscriptions on another machine.
_Avoid_: backup (it isn't the reading history), config (it holds feeds, not settings), state (that is `state.json`)

## Icons

**Site icon**:
The picture shown for a feed, taken from the site: its Apple touch icon when declared (largest), otherwise a declared `<link rel=icon>`, then the conventional `/apple-touch-icon.png` and `/favicon.ico`. Cached under the OS cache directory.
_Avoid_: favicon (that is only one of the sources), logo, avatar

**Letter tile**:
The coloured square with the feed's first letter, shown when a site has no usable icon. Its colour is a stable hash of the feed title.
_Avoid_: placeholder, monogram, default icon

**Icon/image cache**:
Stillwater's on-disk store of fetched site icons and article images, under the OS cache directory. Files are named by a hash of their source URL (so the same picture is stored once), images are scaled and re-encoded to PNG on the way in, and a single faint placeholder stands in for an article image while it loads. It is runtime state, not synced, and separate from both the reading state (`state.json`) and the portable **Feeds file**.
_Avoid_: store (that is the data model), storage (that is Fyne's app-data dir for state.json)
