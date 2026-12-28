# Stillwater: a calm feed reader (Go 1.26+, Fyne v2.8.5, gofeed v1.7.0)

Icon rail + card grid.

    go run ./cmd/stillwater          # the app (state in Fyne's app storage, icons/images in the user cache dir)
    go test ./...                    # unit tests + an end-to-end test against fake sites
    make screenshots                 # regenerate the screenshots in out/ (no display needed)
    make check                       # everything CI runs: vet, lint, mod-check, release-notes test, workflow-lint, race tests, govulncheck

Fyne needs CGO: on macOS the Xcode Command Line Tools, on Linux gcc plus
`libgl1-mesa-dev xorg-dev libxkbcommon-dev libwayland-dev`. See `make` targets with `make help` or in the Makefile.

## Look
Google Material 3 with the Stillwater palette, generated from #3E7A80 (light and dark, following the OS; see palette.png), Roboto and Roboto Mono
(embedded, SIL OFL, see internal/ui/fonts/OFL.txt) and the Material type scale. App icon: Icon.png.
See CLAUDE.md for the macOS build and handoff notes.

## What it does
- **Rail** (left, two icons wide): All and + on top, then one section per category, A–Z, Uncategorised last.
  Within a category feeds are ranked by how likely you are to read them (see Ranking).
  A blue ball marks feeds that have unread posts — whether they arrived since the app was last opened or
  brought to the foreground, or are still unread from before; it clears as those posts are read.
- **Icons** come from the site: Apple touch icon first (largest declared size), then other `<link rel=icon>`
  (largest), then `/apple-touch-icon.png`, `/apple-touch-icon-precomposed.png`, `/favicon.ico`.
  PNG, JPEG, GIF, WebP, ICO and SVG are handled; raster icons are cached as PNG. No icon → coloured letter tile.
- **+** opens a dialog: paste a site or feed URL (feeds are auto-discovered from the page's
  `<link rel=alternate>` or common paths like /feed) and pick a category or type a new one. The category box
  auto-completes against your existing categories as you type; Enter accepts the suggestion.
- **Cards**: site icon, site name, age, post title, then the first 80 words of the post followed by "…".
- **Reader**: clicking a card fetches the post's page and renders its raw HTML as Fyne rich text:
  headings, paragraphs, bold/italic, links, lists, quotes, code blocks, rules and images (downloaded and
  scaled to fit). Scripts, styles, iframes, embeds, forms, SVG, hidden elements, page chrome (nav, aside,
  footer, top-level header) and furniture like related-post rails, share bars, newsletter prompts, ads and
  comment sections (matched by class/id/role) are dropped, for a clean read. It renders the largest
  `<article>`, else `<main>`, else `<body>`, with text scaled up for comfortable reading. If the page can't
  be fetched it falls back to the feed's copy. Esc/Backspace or Back returns to the grid.

## Ranking
Each time you open a post, the feed gets an "open" event. Score = sum of 0.5^(age / 14 days) over its
events, plus a boost of 1 for new feeds that halves every 3 days. Ties go alphabetical. Tunables are at the
top of internal/store/store.go.

## Portable feeds (dotfiles)
Stillwater keeps a small, version-control-friendly copy of just your subscriptions — not your
reading history or cached posts — in your OS config directory:

- Linux: `~/.config/stillwater/feeds.json`
- macOS: `~/Library/Application Support/stillwater/feeds.json`
- Windows: `%AppData%\stillwater\feeds.json`

It is rewritten whenever you add a feed, holds only `url`, `site_url`, `title` and `category` per feed in a
stable (diff-friendly) order, and is safe to commit to a dotfiles repo. On a new machine, drop the file in
place and launch: Stillwater imports any feed it doesn't already have (it never deletes one), then fetches
their posts. Editing the file by hand and relaunching works the same way. The full runtime state
(`state.json`, cached items and icons) lives separately under Fyne's app storage and is not meant for syncing.

## Layout
- cmd/stillwater/   entry point: set up the app, load the store, run
- internal/store/   subscriptions, items, open history, ranking, "new" logic; JSON persistence
- internal/fetch/   feed fetch + discovery, icon discovery, page and image download
- internal/cache/   on-disk icon/image cache: layout, hash naming, scale-on-write, placeholder
- internal/htmlrt/  HTML → Fyne RichText segments, and the 80-word excerpt
- internal/reader/  builds and streams the reader view (Load/Stream) over a Fetcher
- internal/refresh/ concurrent feed-refresh pass (Run → per-feed results)
- internal/subscribe/ turns a typed URL into a ready-to-add subscription (Do)
- internal/feedsfile/ the portable feeds.json: path, load-at-launch, save-on-change
- internal/ui/      rail (rail.go), card grid (grid.go), reader placement, add dialog, lifecycle, main menu

See [DESIGN.md](DESIGN.md) for the architecture and [GLOSSARY.md](GLOSSARY.md) for the vocabulary.

## Building and packaging
`make build` produces a `stillwater` binary with the version baked in. `make package-mac` builds an
ad-hoc-signed `Stillwater.app` (and a zip) using only tools that ship with macOS; `make package-linux`
builds an `x86_64` AppImage. The app ID is `io.github.heyjdp.stillwater` (`FyneApp.toml` and
`cmd/stillwater/main.go` must agree); it decides where user data is stored, so don't change it once
people use the app.

## Continuous integration
`.github/workflows/ci.yml` runs on every push and pull request, and weekly: `golangci-lint` (which also
checks formatting), `actionlint`/`zizmor`/`shellcheck` on the workflows and scripts, `go test -race` on
Linux, macOS and Windows, `govulncheck`, and native cgo builds on all three. A `v*` tag additionally
packages macOS and Linux and publishes a GitHub release, its notes taken from the matching `CHANGELOG.md`
section. Locally, `make check` runs the same checks, and `lefthook install` wires them as git hooks.

## Dependency updates
Dependabot opens weekly, grouped pull requests for Go modules and GitHub Actions (`.github/dependabot.yml`),
each gated by CI. Releases wait a week ("cooldown") before being proposed, except security updates.
