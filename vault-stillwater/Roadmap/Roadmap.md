---
title: Roadmap
tags:
  - roadmap
  - moc
created: 2026-12-17
source: "[[2026-12-17 Quality Uplift]]"
---

# Roadmap

The plan from the [[2026-12-17 Quality Uplift]], in six phases. Phases 1–3 (the quality uplift itself) are **done**; phases 4–6 are the open work, led by the two things nothing else can substitute for: publishing so CI actually runs, and running against real feeds. Each fix is its own note in `Roadmap/Fixes/`, and its `status` property drives the tracker below.

> [!important] Why publishing and real feeds come next
> The whole CI, Dependabot, packaging and release machinery ([[F07 Multi-OS CI pipeline|F07]]–[[F09 macOS and Linux packaging|F09]]) is inert until the project is a git repo on GitHub ([[F11 Publish to GitHub]]). And every feature below should be shaped by what real feeds actually do ([[F12 Run against real feeds]]) — the app has never fetched one.

## Dependency graph

```mermaid
flowchart LR
    F02["F02 golangci-lint v2 gate"] --> F03["F03 Idiomatic cleanups"]
    F01["F01 Restructure to cmd and internal"] --> F07["F07 Multi-OS CI pipeline"]
    F01 --> F09["F09 macOS and Linux packaging"]
    F07 --> F11["F11 Publish to GitHub"]
    F08["F08 Dependabot and lefthook"] --> F11
    F09 --> F11
    F11 --> F12["F12 Run against real feeds"]
    F12 --> F14["F14 Feed management"]
    F12 --> F17["F17 Conditional GET and per-feed errors"]
    classDef p1 fill:#2f7ad622,stroke:#2f7ad6
    classDef p3 fill:#30a46c22,stroke:#30a46c
    classDef p4 fill:#f76b1522,stroke:#f76b15
    classDef p5 fill:#8e4ec622,stroke:#8e4ec6
    classDef p6 fill:#d6409f22,stroke:#d6409f
    class F01,F02,F03 p1
    class F07,F08,F09 p3
    class F11,F12 p4
    class F14 p5
    class F17 p6
    class F01,F02,F03,F07,F08,F09,F11,F12,F14,F17 internal-link;
```

Phase colours: <span style="color:#2f7ad6">■</span> 1 layout & code · <span style="color:#30a46c">■</span> 3 infrastructure · <span style="color:#f76b15">■</span> 4 ship & validate · <span style="color:#8e4ec6">■</span> 5 features · <span style="color:#d6409f">■</span> 6 fetch & reader. An arrow `A → B` means *do A before B*.

## Phases

### Phase 1: Layout & code quality
Goal: the house `cmd/` + `internal/` layout, a working lint gate, and no reachable CVEs.
- [[F01 Restructure to cmd and internal]]
- [[F02 golangci-lint v2 gate]]
- [[F03 Idiomatic cleanups]]
- [[F05 slog, run() and version]]
- [[F06 Upgrade off reachable CVEs]]

### Phase 2: Platform UX
Goal: feel native on macOS.
- [[F04 macOS main menu]]

### Phase 3: Project infrastructure
Goal: the same automation and docs `vlt` has.
- [[F07 Multi-OS CI pipeline]]
- [[F08 Dependabot and lefthook]]
- [[F09 macOS and Linux packaging]]
- [[F10 Engineering docs]]

### Phase 4: Ship & validate
Goal: the automation actually runs, and the app meets real feeds.
- [[F11 Publish to GitHub]]
- [[F12 Run against real feeds]]

### Phase 5: Feature polish
Goal: everyday feed-reader features, once real use shows what's missing.
- [[F19 Portable feeds export]] — **done** (shipped ahead of the rest of the phase)
- [[F20 Cosmetic UI tweaks]] — **done** (rail ball for unread, category auto-complete, bigger card type, 80-word excerpt)
- [[F21 Reading comfort and clean reader]] — **done** (card/reader line-height, +25% reader text, tighter cards, junk-section filtering)
- [[F13 macOS polish and lifecycle tidy]] — **done** (window-size persistence, live dark/light, stoppable refresh ticker)
- [[F14 Feed management]] — **done** (remove, rename, change category by drag or menu, OPML import/export)
- [[F15 Rail icon tooltips]] — **reverted** (a hover label was built, but it flickered on mouse movement and the feed name wasn't worth it; the rail has no tooltips)
- [[F16 Reading affordances]] — **done** (mark-all-read, unread-only filter, keyboard card navigation)

### Phase 6: Fetch & reader hardening
Goal: fetch politely and render long pages well.
- [[F17 Conditional GET and per-feed errors]] — **done** (If-None-Match/If-Modified-Since → 304; muted per-feed error dot)
- [[F18 Long-page limits and lazy images]] — **done** (incremental images; long-page cap)

## Tracker

![[Roadmap.base]]

## Progress

Each fix note's `status` is one of `todo`, `in-progress`, or `done`. The **Progress** view counts them by phase.

> [!success] Phases 1–3 are done (2026-12-17)
> The quality uplift — restructure, lint gate, code cleanups, structured `main`, the CVE bump, the macOS menu, and the full CI/packaging/docs scaffolding — is implemented and `make check` is green. Each change went through independent code, documentation and tooling verification (see [[2026-12-17 Quality Uplift]]).

> [!success] F19 shipped early (2026-12-17)
> [[F19 Portable feeds export]] (a dotfiles-friendly `feeds.json`) was implemented and verified (`make check` green) ahead of the rest of phase 5, on request — a clean subscription export separate from `state.json`, imported additively on launch.

> [!todo] Phases 4–6 are otherwise open
> Nothing is published yet ([[F11 Publish to GitHub]]) and the app has not been run against real feeds ([[F12 Run against real feeds]]). The remaining feature and hardening work in phases 5–6 should follow what real use turns up.
