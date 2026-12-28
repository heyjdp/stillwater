# CLAUDE.md: Stillwater, a calm desktop feed reader (Go + Fyne)

This is Stillwater, a calm desktop feed reader you are here to run and polish. It builds and
`make check` passes on both macOS and Linux (see "Set up and build" and "Verified so far" below),
but it has **not yet been run against the owner's real feeds** — the standing job is to find and
fix the parsing, icon and layout issues that only real-world use turns up.

## Product spec (from the owner; keep to it)
- The app is **Stillwater**: a calm feed reader. Keep the UI quiet: no badges with counts, no
  attention-grabbing colour beyond the single blue new-items ball.
- Layout: **icon rail + card grid**, not the classic three-panel reader.
- **Rail** on the left, **two icons wide**. Top row: "All feeds" and a **+** button.
  Then one section per **category** (A–Z, "Uncategorised" last). Within a category, feeds are sorted by
  **how likely the user is to read them**, learned from past behaviour (see Ranking).
  Each **category heading is clickable** — it fills the grid with every feed in that category (newest
  first) — and its **right-click / two-finger-tap menu renames the category** (not Uncategorised). A feed
  icon can be **dragged between categories**; the drop target highlights, and the move is saved to
  `state.json` and `feeds.json`. A feed icon's own context menu holds only **Remove feed**: its name is a
  first-class label and its category is changed by dragging, so neither is a menu item.
  The **selected rail item** carries a Material 3 active indicator — a filled primary-container pill behind
  the chosen feed (or the "All feeds" tile when all feeds show), and a secondary-container chip on the
  selected category heading; the quieter "All feeds"/+ actions rest at secondary-container.
- Feed icons come from the site: **Apple touch icon if available**, otherwise the favicon.
- A **blue ball** in the icon's corner means the feed has **unread posts** — whether new since the app was
  last opened/foregrounded, or still unread from before. It clears only as those posts are read (opened),
  not merely by selecting the feed.
- **+** opens a dialog to add a feed (site URL or feed URL) and choose or create a **category**. The category
  box **auto-completes** against existing categories as you type; **Tab** takes the suggestion
  (completing a known category), **Enter** adds the feed. Open the dialog with ⌘N / Ctrl-N.
- **Cards** show the site icon, the post title ("page header"), then the **first 80 words** of the post
  followed by an ellipsis. The card title and body use a type scale 25% larger than the base Material steps.
- Clicking a card opens a **reader page**: the post's page is fetched and its **raw HTML rendered as rich
  text**, ignoring JavaScript and anything that isn't plain HTML.
- Look and feel: **Google Material 3** structure with the **Stillwater palette** (a tonal-spot scheme
  generated with material-color-utilities from the source colour #3E7A80, muted deep teal; light and dark
  follow the OS) and **Roboto / Roboto Mono** fonts. palette.png shows the key colours; internal/ui/theme.go holds
  them all. App icon: Icon.png (a drop above still-water ripples, 1024 px with macOS-style padding).

## Stack
- Go 1.26+ (`go.mod` says `go 1.26.0` with `toolchain go1.27.5`, the patched Go CI uses), Fyne v2.8.5,
  gofeed v1.7.0, golang.org/x/net/html, golang.org/x/image (scaling, WebP), github.com/fyne-io/image/ico
  (favicon.ico). Keep dependencies current with `go get` + `go mod tidy`; CI's `govulncheck` gate catches
  reachable CVEs (that is how x/image was moved off a vulnerable release).
- Fyne needs **CGO**. On macOS that means the Xcode Command Line Tools.
- **Layout follows cmd/ + internal/** (like the sibling `vlt` project): the entry point is
  `cmd/stillwater/main.go`; all packages live under `internal/`.

## Set up and build on macOS
```sh
xcode-select --install            # if `clang --version` fails
brew install go                   # or the go.dev installer; need Go >= 1.26
go version
make check                        # vet, lint, mod-check, release-notes test, workflow-lint, race tests, govulncheck
go run ./cmd/stillwater           # launch the app
```
`make check` runs exactly what CI runs. It needs these tools on the PATH (install with `go install` /
Homebrew; CI pins their versions): `golangci-lint` (**v2.14+** — older releases can't read Go 1.27's
stdlib export data), `govulncheck`, `gofumpt`, `actionlint`, `zizmor`, `shellcheck`, `detect-secrets`.
`lefthook install` wires the same checks as git hooks.

First build compiles Fyne's GLFW/OpenGL bindings and takes a few minutes; later builds are fast.
OpenGL deprecation warnings from the macOS SDK during the build are expected and harmless; the Makefile
silences the related `-lobjc` duplicate-library linker warning.

Package a proper .app:
```sh
make package-mac                  # ad-hoc-signed Stillwater.app + dist/ zip, macOS tools only
make package-linux                # x86_64 AppImage (on Linux)
```
Identity: the repo is **github.com/heyjdp/stillwater** (also the Go module path) and the app ID is
**io.github.heyjdp.stillwater** (`FyneApp.toml` and the `appID` const in `cmd/stillwater/main.go` must
match). The app ID decides where user data is stored, so don't change it once people use the app.

Regenerate screenshots headlessly: `make screenshots` (runs `SHOTS_DIR=$PWD/out go test ./internal/ui -run '^TestDemo$'`, writes out/*.png).

## Where things live
- `cmd/stillwater/main.go`: the entry point — sets up `slog`, creates the app, applies `ui.Theme{}`,
  loads the store from Fyne app storage (`a.Storage().RootURI()`, on macOS under
  ~/Library/Application Support/fyne/<app id>/), cache in `os.UserCacheDir()/stillwater` (icons/, images/).
  `run()` returns an error instead of calling `log.Fatal`; `version` is set via `-ldflags`.
- Portable feeds: the **Feeds file** concept lives in `internal/feedsfile` (a `*feedsfile.File`, the one
  home for where `feeds.json` is, loading it at launch and saving it on change). `cmd/stillwater/main.go`
  builds it with `feedsfile.DefaultPath` and `feedsfile.New`, imports additively at launch with
  `(*File).LoadInto`, and hands it to the UI as `App.Feeds`; `internal/ui` rewrites it via
  `App.Feeds.Save` (`syncFeedsFile`, nil = disabled) when the subscription set changes. The module is a
  thin owner over the store primitives `Store.Subscriptions`, `ImportSubscriptions`, `ReadSubscriptions`,
  `WriteSubscriptions` (and `Remove` — drops a feed and its open-event history; used by the rail's
  Remove-feed context menu). Separate from `state.json`; meant for dotfiles. Export shape is pinned by
  `ExampleStore_Subscriptions`.
- `internal/subscribe/`: the **subscribe operation** — `Do(ctx, Fetcher, rawURL, category) → (*Result,
  error)`. It discovers the feed and its first items, fetches the site icon, and sets the category,
  returning a `Result` with **no store or UI side-effects** (the UI's `applySubscription` adds it). Takes a
  consumer-defined `Fetcher` interface (Discover+Icon) satisfied by `*fetch.Client`; a fake fetcher makes
  discovery, the tolerated icon failure, and the error path testable without a window.
- `internal/store/`: data model (Feed, Item, OpenEvent), JSON persistence (`state.json`, atomic write, 0600),
  ranking (`Score`, `Ordered`), new-item logic (`Merge` sets FirstSeen; `HasNew`), per-category items
  (`ItemsForCategory`, `HasCategory`, `RenameCategory` — moves every feed in a category to a new name),
  and OPML import/export (`opml.go`: `ExportOPML`, `ParseOPML` —
  categories map to outline nesting). `Feed.ETag`/`LastModified` persist conditional-GET validators;
  `Feed.LastError`/`LastErrorAt` are transient (`json:"-"`). Pure Go, well tested.
- `internal/fetch/`: HTTP client (20s timeout, 5 MB page cap), feed discovery (`Discover`: direct feed, then
  `<link rel=alternate>`, then /feed, /rss, /feed.xml, /atom.xml, /index.xml, /rss.xml), icon discovery
  (`IconCandidates`, `Icon`), article page and image download (images scaled to ≤1400 px, cached as PNG).
  The **on-disk cache** (where icons/images live, their hash naming, scale-on-write, read-through, the
  placeholder) is **not** fetch's job — it is owned by `internal/cache`; `Icon`/`Image` fetch bytes and
  write them through `c.cache`, and `fetch.Client.Cache()` exposes the same cache so the reader shares it.
  `setBrowserHeaders` sends a **desktop-browser `User-Agent`** plus `Accept`/`Accept-Language` (consts in
  fetch.go), because Cloudflare-fronted publishers 403 a bot-named UA. Some (The Atlantic) block non-browser
  clients by TLS fingerprint regardless of headers — see the Atlantic note in "Not yet done". `FetchCond`
  does conditional GET (If-None-Match / If-Modified-Since → 304) and is the only feed-download entry point;
  pass `"", ""` for an unconditional GET.
  Keep no personal data in headers.
- `internal/cache/`: the **icon/image cache module** — `*cache.Cache` (`New`, `ImagePath`, `PutImage`,
  `PutIconPNG`, `PutIconSVG`, `Placeholder`). The one home for the on-disk layout (`icons/`, `images/`
  under one root), content-addressed naming (`hashOf`, 16 hex — never collides with the `_`-prefixed
  placeholder), scale-on-write (`shrink`+`writePNG`), read-through (`ImagePath`), and `0o750` creation —
  all of which used to be re-derived in `fetch` (twice) and `reader` (the placeholder). `fetch` writes
  through it; `reader` takes its placeholder from it. Fyne-free, tested with a temp dir.
- `internal/htmlrt/`: HTML → Fyne `RichText` segments (`Convert` for pages, `Fragment` for feed HTML),
  `Excerpt` (first N visible words + "…") and `WordCount` (visible-word count, used to tell a full
  syndicated article from a teaser in the reader fallback).
- `internal/reader/`: the **reader module** — a deep module behind `New` + `Load` + `Stream`. `Load`
  fetches the post's page, converts it (htmlrt), falls back to the feed copy (full-text vs teaser, the
  Atlantic case), caps an over-long page (`capSegments`) and lays it out into per-image RichText blocks
  (`splitBlocks`, recursing into list items so nested gallery images map to their block); `Stream`
  downloads the images one at a time and swaps each into its own block via an injected `apply` (fyne.Do
  in the app, a direct call in tests). Depends on a consumer-defined `Fetcher` interface (page+image),
  satisfied by `*fetch.Client`; tests use an in-memory fake, so the module is tested with no window.
  `reader.New(f, c)` takes a `*cache.Cache` (from `fetch.Client.Cache()`) for the image-loading
  `placeholder` — it no longer generates the placeholder PNG itself.
- `internal/refresh/`: the **refresh module** — `Run(ctx, Fetcher, []Target) []Result`. It fetches each
  target concurrently (conditional GET + optional icon), classifies the outcome (`Failed`/`Unchanged`/
  `Updated`) and returns a `Result` per target **without touching the store**; the caller applies each on
  its own thread (`App.applyRefresh`). The `Fetcher` interface (FetchCond+Icon) is satisfied by
  `*fetch.Client`; a fake fetcher makes the three-way state machine assertable with no UI.
- `internal/ui/`: `app.go` (the coordinator — holds the current `selection` (see `selection.go`), swaps the grid
  and reader in `main`, wires the modules, and holds the add dialog, refresh orchestration, lifecycle and
  main menu incl. OPML import/export; add feed — `ShowAddDialog` collects URL+category, `AddFeed` runs
  `subscribe.Do` off the UI thread and `applySubscription` adds the `subscribe.Result` to the store on it;
  rail feed context menu — `showFeedMenu`/`confirmRemoveFeed`/
  `RemoveFeed` (Remove feed only: a feed's name is first-class and its category is changed by dragging, so
  neither is a menu item); rail category-heading context menu — `showCategoryMenu`/`showRenameCategory`/
  `RenameCategory` (over `Store.RenameCategory`); category selection — `SelectCategory`;
  `MoveFeed`/`RenameCategory`; `MarkAllRead` (store mutation, over the grid's current selection);
  session activity — `enterActive` (launch/foreground: advance `Baseline`, stamp active) and `recordActive`
  (also on exit/stop) concentrate the `Baseline`/`LastActive` invariant that was once inlined at four sites;
  `Reload` asks the `selection` what to show (`resolve` → items+title, repairing a vanished category; `errNote`)
  and hands it to the grid via `grid.show`; `onKey`
  routes keys (grid navigation vs reader back-out); reader view — `Open` drives `reader.Load`/
  `reader.Stream`, `ShowReader` places the article column; refresh — `RefreshAll` snapshots
  `refresh.Target`s on the UI thread, runs `refresh.Run` off it, and folds each `refresh.Result` back with
  `applyRefresh`; window-size persistence — `RestoreWindowSize`/`saveWindowSize`; live theme —
  `a.Settings().AddListener` in `Start`),
  `grid.go` (the **grid module** — a `cardGrid` struct owning the card grid widget, its header (title,
  unread count, the unread-only filter and mark-all-read / refresh buttons), the keyboard focus ring and
  the `card` template. The App calls `show(items, title, errNote)`; the grid keeps the full set (`all`)
  and derives the visible slice (`items`) from `unreadOnly`, so `toggleUnreadOnly` re-filters with no store
  round-trip. `onKey`/`moveCursor`/`columns`/`openAt`/`cursor` do keyboard nav; it reaches the App through
  `gridActions` callbacks — `open`, `markAllRead`, `refresh`),
  `rail.go` (the **rail module** — a `rail` struct owning the "All feeds"/＋ row, per-category sections,
  and all drag-to-recategorise state/widgets; the App reaches it through `railActions` callbacks and one
  `build(groups, baseline, selFeed, selCat)` call. `region` lays it beside the grid; `dragTo`/`drop`/
  `highlight`/`sectionAt` do the drag, hit-testing headers with `Driver().AbsolutePositionForObject`),
  `widgets.go` (tap wrapper with primary `Tapped`, secondary `TappedSecondary`, and `Dragged`/`DragEnd`;
  icon tiles; corner dots via `ballLayout{bottom}` — `cornerBall`
  (unread, top-right) and `errorMark` (refresh error, bottom-right); max-width layout; and the
  category `completionEntry` — `AcceptsTab` returns true only while a suggestion is showing so Tab
  completes it in place and otherwise moves focus; Enter calls `onSubmit`), `theme.go` (Stillwater
  Material 3 scheme incl. the container roles `colorPrimaryCont`/`colorSecondaryCont` used for rail
  active indicators and chips, Roboto, type scale), `selection.go` (the `selection` type — the
  `{all|feed|category}` state machine, the vanished-category self-repair, and the state→query/title/errNote
  mapping, tested directly),
  `about.go` (the **About dialog** — `readBuildDetails`/`buildDetails.String`/`issueURL` (pure, window-free) gather
  version, commit, build time and the Go/platform/Fyne versions from `debug.BuildInfo`; `showAbout` presents them with
  copy-details and report-a-bug buttons, wired into a **Help** menu whose "About" item macOS promotes to the
  application menu's "About Stillwater"; `App.Version` is set from `main.version`),
  `fonts/` (embedded Roboto TTFs + OFL licence),
  `demo_test.go` (fake sites + screenshots).
- Project scaffolding: `Makefile`, `.golangci.yml`, `.lefthook.yml`, `.github/` (CI + Dependabot),
  `packaging/` (macOS .app, Linux AppImage, release-notes), `DESIGN.md`, `GLOSSARY.md`, `CHANGELOG.md`, `LICENSE`.

## Rules and gotchas
- **Threading:** the store is not goroutine-safe. Network work runs in goroutines; every store mutation
  and widget update goes back through `fyne.Do(...)`. Keep it that way.
- **RichText paragraphs:** a paragraph is its inline segments followed by
  `&widget.TextSegment{Style: widget.RichTextStyleParagraph}`. A bare `ParagraphSegment` does not break
  lines outside list items (it is used only inside `ListSegment` items). Headings need the same trailing break.
- **RichText images** render at half their pixel width and never shrink, which is why images are downscaled
  to 1400 px before use (reader column is 760 pt).
- **Incremental image loading (per-block, so scrolling never blocks) — now in `internal/reader`:**
  `htmlrt.Convert`/`Fragment` no longer download images. The `ImageFunc` returns a *placeholder* URI
  immediately and each image's segment + source is recorded in `Page.Images` (and returned from `Fragment`).
  The reader is **not** one big RichText: `reader.splitBlocks` turns the converted article into a column of
  blocks — any top-level segment that *contains* an image (a bare `*widget.ImageSegment`, or a
  `*widget.ListSegment` whose items hold images, as a Vogue-style gallery nests one image per slide) becomes
  its own block, and image-free runs (prose, text-only lists) are gathered into blocks that never refresh.
  Images can be **nested inside list items**, so each `ImageRef` is mapped to its block by a recursive walk
  (`segmentHasImage`/`registerImages` — do not assume images are top-level: that bug showed only the first
  gallery image). `reader.Load` returns the blocks; `App.Open` shows them immediately, then calls
  `reader.Stream` which downloads the real images one at a time on a goroutine and, for each, sets
  `ref.seg.Source` and calls **`Refresh()` on only that image's block** (never the whole article) via the
  injected `apply` (`fyne.Do` in the app). This is the fix for a long, picture-heavy page freezing
  scrolling: a single-RichText reader had to re-wrap all the text and re-decode every image on every
  refresh (an unresponsive-UI / beachball), whereas refreshing one block re-lays-out only that block (a
  prose block, or one gallery list's handful of images), so the rest of the page never moves work to the UI
  thread. The faint placeholder PNG is generated once in the image cache (`cache.Placeholder`, which
  `reader.placeholder` wraps as a `fyne.URI`). Leaving the
  reader (`showGrid`) cancels in-flight loads via `App.readerCancel`, which cancels the context passed to
  `reader.Stream`. Keep the per-image download off the main thread and the segment mutation + refresh
  inside `fyne.Do`.
- **Reader links wrap across lines.** `<a>` is rendered as a stock `*widget.HyperlinkSegment` (htmlrt.go).
  This concrete type matters: Fyne's RichText word-wraps only `*TextSegment` and `*HyperlinkSegment` (it
  splits them in `updateRowBounds`), so a long link breaks across lines instead of running off the side of
  the reader column. Any custom wrapper type is rendered as one atomic inline object that never wraps — the
  earlier `linkSegment`/`steadyLink` workaround did exactly that and had to be dropped. (That workaround
  existed to stop the hyperlink re-measuring its text on hover under the reader's scaled theme; in Fyne
  v2.8.5 hover only toggles a 1px underline overlay — `MouseMoved` calls `BaseWidget.Refresh()`, not
  `syncSegments`, so it no longer re-measures — so the stock widget is safe here.) Tapping opens the URL.
- **Reader header alignment:** the site favicon and site name are each wrapped in `container.NewCenter` in an
  `HBox` so they sit on the same vertical centre line (HBox stretches children to the row height).
- **GridWrap** sizes every cell from the template's MinSize; the card template (in `grid.go`'s `newGrid`)
  carries a fixed-size rect (`cardW` × `cardH`, consts in internal/ui/app.go). Changing card size means
  changing those constants.
- **Theme colours** are resolved when widgets are built (`col(...)` in internal/ui/theme.go). The UI is rebuilt on
  every `Reload`, but a live OS light/dark switch may leave some canvas objects stale until the next reload.
  Fix by listening to `a.Settings().AddListener` and calling `Reload` + re-setting content if it matters.
- **Reader filtering:** drops script, style, noscript, template, iframe, object, embed, svg, math, canvas,
  form controls, audio/video, nav, aside, footer, dialog, hidden elements, the top-level header when it
  falls back to `<body>`, and **elements whose class/id/role marks them as page furniture** (related-post
  rails, share/follow bars, newsletter/subscribe prompts, ads, comments — see `junkPatterns` in htmlrt.go).
  Renders the largest `<article>`, else `<main>`, else `<body>`. **Photo galleries** (a `<ul>`/`<ol>`
  whose items carry images, as Vogue marks up each slide) are flattened by `conv.galleryList` into a flat
  run of image + caption blocks instead of a bulleted list (bullets beside full-width photos look wrong,
  and nesting the images defeats the per-block reader). A slide whose image was dropped past the image cap
  (`maxImages`, 60, in `internal/reader`) is **skipped**, not left as orphaned caption text, and
  `Page.GalleryTruncated` then tells the reader (`reader.segments`) to append a `readerNote` pointing at
  "Open in browser" (regression: a 98-slide Vogue gallery once rendered bullets beside photos and dumped
  the over-cap slides' captions as a wall of text).
  **Fallback when the page can't be
  fetched/used** (`reader.segments`, the implementation behind `reader.Load`): if the feed's own copy is a
  full article (`htmlrt.WordCount` ≥ `fullArticleWords`, 150) it is shown plainly, with *no* error note —
  this is the Atlantic case, where Cloudflare blocks the page but the RSS has the whole post. A short
  teaser, or empty content, instead gets a quiet `readerNote` pointing at the always-present "Open in
  browser" button. Over-long pages are truncated by `reader.capSegments` (`maxReaderSegments`). These
  constants and the fallback logic now live in `internal/reader`, not `internal/ui`.
- **Reading comfort:** card body and reader scale via `container.NewThemeOverride` with `scaledTheme`
  (internal/ui/theme.go): the card excerpt gets ~+15% line-height; the reader gets +25% on all text sizes
  and a generous line-height (`readerLineSpacing`). Only those subtrees are affected, not the rail or
  header. Card size is `cardW`×`cardH` (380×340).
- **Heading breaks:** RichText headings are `Inline`, so each needs a trailing
  `&widget.TextSegment{Style: widget.RichTextStyleParagraph}` or the next paragraph runs onto its line.
  htmlrt's in-code headings add it; the reader's prepended title heading (in `reader.segments`, used when
  the page has no `<h1>` and in the feed-fallback path) adds the same `headBreak`.
- **Ranking:** score = Σ 0.5^(age/14 days) over the feed's open events + a new-feed boost of 1 halving every
  3 days. Tunables at the top of internal/store/store.go.
- **Blue ball baseline:** `App.Baseline` = `Store.LastActive` at launch and on each foreground event;
  `LastActive` is written on launch, on leaving the foreground and on stop. This invariant lives in two
  helpers — `enterActive` (launch/foreground: advance `Baseline` to the stored `LastActive`, then stamp it
  to now) and `recordActive` (stamp only; also called on exit/stop) — not inlined at the call sites.
- Don't add sample/fake feeds to the real app; fake sites live only in internal/ui/demo_test.go.

## Verified so far (macOS + Linux-headless)
- `make check` is green: `go vet`, `golangci-lint run` (0 issues), `go mod tidy -diff`/`verify`,
  `go test -race -shuffle=on`, `govulncheck` (no vulnerabilities), and the release-notes script test.
- The end-to-end test discovers six fake sites, fetches Apple touch icons and a favicon.ico, checks rail
  order, 80-word excerpts (`fetch.ExcerptWords`), and that the reader drops scripts, nav, hidden elements and footers.
- Screenshots of the grid, reader, single-feed view, add dialog and dark mode are in out/ (`make screenshots`).

## Done since the handoff
- Restructured to `cmd/stillwater` + `internal/*`; added the full quality scaffolding (`.golangci.yml`,
  `.lefthook.yml`, `Makefile`, multi-OS CI, Dependabot, `packaging/`, `DESIGN.md`, `GLOSSARY.md`,
  `CHANGELOG.md`, `LICENSE`) modelled on the sibling `vlt` project.
- macOS **main menu**: Add Feed ⌘N, Refresh ⌘R (`App.installMenu`).
- `main` now uses `slog` and a `run() error`; version is embedded via `-ldflags`.
- Upgraded `golang.org/x/image` and `golang.org/x/net` off reachable CVEs; small idiomatic cleanups.

## Not yet done / suggested next steps
1. Run against real feeds (owner's subscriptions) and fix parsing, icon and layout issues found.
2. Retina icon sharpness, if it ever looks soft (icons cache at 256 px, shown at 22–44 pt with
   `ImageScaleSmooth`, so they should be crisp). Window-size persistence and live dark-mode switching
   are **done** (`App.RestoreWindowSize`/`saveWindowSize`, and the `a.Settings().AddListener` in `Start`).
3. Feed management: **remove feed** (feed icon's menu), **change category** (drag between rail sections),
   **rename category** (category heading's menu → `Store.RenameCategory`) and **OPML import/export** are
   all done. There is deliberately no feed-rename (the feed name is first-class). Possible extras: reorder
   categories, bulk actions.
4. **Done:** mark-all-read + unread-only filter (`MarkAllRead`, `toggleUnreadOnly`, header buttons);
   keyboard card navigation (`onKey`/`moveCursor`/`cursor`, focus ring in `card`). Rail hover tooltips were
   tried and **removed** — the popup flickered on every pixel of mouse movement and the feed name wasn't
   worth it (names are on the cards and reader header). Possible extras: vim keys (j/k), a shortcut for
   mark-all-read.
5. **Done:** conditional GET (`fetch.FetchCond`, `Feed.ETag`/`LastModified`); per-feed error state
   (`Feed.LastError`, the rail's muted bottom-right dot via `errorMark`, and the header note).
6. **Done:** very long pages are capped (`reader.capSegments`/`maxReaderSegments`). Lazy incremental image
   loading was already done (see the incremental-image-loading note above).
7. **The Atlantic / hard Cloudflare blocks (investigated 2026-12-18).** Not a paywall: the Atlantic's
   RSS carries the *full* article text, but its article *pages* return 403 to any non-browser client
   (Cloudflare TLS/JA3 fingerprinting — reproduced with `curl` from a residential IP using the exact
   browser headers). No header change passes it; only a real browser engine or a TLS-impersonating
   client (e.g. utls/`bogdanfinn/tls-client`) would, and that is a brittle arms-race dependency not
   worth adding for a calm reader. The reader therefore shows the full feed text with no error note
   (see `LoadArticle` + `htmlrt.WordCount` + `fullArticleWords`). If page fidelity (images, exact
   layout) is ever wanted for such sites, a uTLS fetch fallback is the route — weigh the fragility.
