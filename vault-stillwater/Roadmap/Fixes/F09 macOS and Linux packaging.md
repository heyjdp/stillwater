---
id: F09
title: macOS and Linux packaging
aliases:
  - F09
tags:
  - fix
  - packaging
severity: medium
status: done
phase: 3
area: packaging
review_finding: "#4"
files:
  - Makefile
  - packaging/macos/build-app.sh
  - packaging/macos/Info.plist
  - packaging/linux/build-appimage.sh
  - packaging/linux/stillwater.desktop
  - packaging/release-notes.sh
  - packaging/release-notes-test.sh
depends_on:
  - "[[F01 Restructure to cmd and internal]]"
created: 2026-12-17
---

# F09: macOS and Linux packaging

## Problem
There was no way to produce an installable app — no `.app`, no AppImage, no release notes, no release pipeline.

## Impact
No distributable build; "run it" meant `go run` only.

## Fix (as shipped)
- `make package-mac`: ad-hoc-signed `Stillwater.app` + zip, using only macOS tools (sips, iconutil, plutil, codesign, ditto); `Info.plist` templated with the app ID, version, build and `LSMinimumSystemVersion` 13.0.
- `make package-linux`: `x86_64` AppImage via a SHA-pinned `appimagetool` + runtime, with a validated `.desktop` entry (category `Network;News;Feed;`) and a 256 px icon.
- `packaging/release-notes.sh` extracts a tag's CHANGELOG section (and `release-notes-test.sh` tests it); the CI `release` job publishes a GitHub release from it on a `v*` tag.
- Version baked via `-ldflags` (see [[F05 slog, run() and version]]).

## Acceptance criteria
- [x] `make build` and `make screenshots` work; shellcheck clean on all scripts
- [x] `release-notes-test.sh` passes; CHANGELOG has the required dated `[0.1.0]` section
- [ ] A real `make package-mac` / `package-linux` artifact built and launched — pending [[F11 Publish to GitHub]] / [[F12 Run against real feeds]]

## Outcome
Shipped; scripts lint clean and the release-notes extractor is tested. The `.app`/AppImage builders run on their native OS and have not yet produced a shipped artifact.

## Related
- [[F05 slog, run() and version]] · [[F10 Engineering docs]] · [[Roadmap]]
