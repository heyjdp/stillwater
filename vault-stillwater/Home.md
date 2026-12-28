---
title: Stillwater Knowledge Base
tags:
  - moc
aliases:
  - Index
  - MOC
created: 2026-12-17
---

# Stillwater Knowledge Base

**Stillwater** is a calm cross-platform desktop feed reader written in Go with a [Fyne](https://fyne.io) GUI. It reads RSS, Atom and JSON feeds and shows them as an **icon rail + card grid**, with a single blue ball as the only "unread items" signal.

This vault is the working notebook for the project: architecture notes, the maths behind the ranking, review findings, design decisions, and the fix roadmap.

> [!abstract] Current state (2026-12-17)
> The Go code was already solid; the [[2026-12-17 Quality Uplift|quality uplift]] brought the *project* up to the sibling `vlt` standard — a `cmd/` + `internal/` layout, a golangci-lint v2 gate, multi-OS CI, packaging and release, and these docs. `make check` is green and `govulncheck` is clean. The app has still **never been run against real feeds or confirmed on a live macOS GUI** — that is the top of the [[Roadmap]].

## Map of content

```mermaid
graph LR
    Home --> Arch["Architecture Overview"]
    Home --> Review["2026-12-17 Quality Uplift"]
    Home --> Maths["Ranking Model"]
    Arch --> Reading["Reading Flow"]
    Arch --> Storage["Storage Format"]
    Arch --> Life["Refresh and Lifecycle"]
    Maths --> Ball["New-items Baseline"]
    Review --> Roadmap["Roadmap"]
    Roadmap --> ADR1["ADR-001 Behavioural feed ranking"]
    Roadmap --> ADR2["ADR-002 Render article HTML as RichText"]
    Maths --> ADR1

    class Arch,Review,Maths,Reading,Storage,Life,Ball,Roadmap,ADR1,ADR2 internal-link;
```

### Architecture
- [[Architecture Overview]]: layers, packages and dependencies
- [[Reading Flow]]: what happens between a card tap and the rendered article
- [[Storage Format]]: `state.json`, the icon/image cache, and what is state vs. cache
- [[Refresh and Lifecycle]]: foreground/background events, the blue ball baseline, and the refresh goroutines

### Maths
- [[Ranking Model]]: the time-decayed open score, with numbers
- [[New-items Baseline]]: the interval logic behind the blue ball

### Reviews and decisions
- [[2026-12-17 Quality Uplift]]
- [[ADR-001 Behavioural feed ranking]]
- [[ADR-002 Render article HTML as RichText]]

### Roadmap
- [[Roadmap]]: phased plan
- [[Roadmap.base|Fix tracker]]: live table of every fix note

![[Roadmap.base#Open by phase]]

## Conventions
- Fix notes live in `Roadmap/Fixes/` and use the [[Fix Template]]. Each one has an `F##` alias, so `[[F01]]` resolves.
- Decision records live in `Decisions/` and use the [[Decision Template]].
- Diagrams are Mermaid; maths is LaTeX (`$inline$`, `$$block$$`).
- Code references use repo-relative paths, e.g. `internal/store/store.go:197`.
