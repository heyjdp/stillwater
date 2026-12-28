---
id: F11
title: Publish to GitHub
aliases:
  - F11
tags:
  - fix
  - release
severity: high
status: todo
phase: 4
area: release
review_finding: 
files: []
depends_on:
  - "[[F07 Multi-OS CI pipeline]]"
  - "[[F08 Dependabot and lefthook]]"
  - "[[F09 macOS and Linux packaging]]"
created: 2026-12-17
---

# F11: Publish to GitHub

## Problem
The working directory is **not a git repository**, and there is no `github.com/heyjdp/stillwater` remote. Everything built in phase 3 — CI, Dependabot, lefthook, the tag-driven release — is inert without it.

## Impact
No automation runs, no dependency PRs arrive, no hooks install, and no release can be cut. The module path and app ID already assume this remote.

## Fix
1. `git init`, add a first commit of the current tree (everything already passes `make check`).
2. Create the GitHub repo `heyjdp/stillwater`, push `main`.
3. `lefthook install` (after installing `detect-secrets`).
4. Confirm the CI workflow runs green on all three OSes; enable branch protection.
5. Tag `v0.1.0` to exercise the packaging + release jobs.

## Acceptance criteria
- [ ] Repo pushed; CI green on Linux, macOS and Windows
- [ ] `lefthook` hooks installed and passing locally
- [ ] `v0.1.0` release published with the `.app` zip and the AppImage

## Related
- [[F07 Multi-OS CI pipeline]] · [[F12 Run against real feeds]] · [[Roadmap]]
