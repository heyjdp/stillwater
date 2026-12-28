---
id: F08
title: Dependabot and lefthook
aliases:
  - F08
tags:
  - fix
  - ci
severity: medium
status: done
phase: 3
area: ci
review_finding: "#3"
files:
  - .github/dependabot.yml
  - .lefthook.yml
created: 2026-12-17
---

# F08: Dependabot and lefthook

## Problem
No automated dependency updates and no local pre-commit/pre-push gate, so dependencies would drift and problems would only surface in CI (once there was CI).

## Impact
Stale, possibly-vulnerable dependencies; formatting/lint/test failures caught late rather than before commit.

## Fix (as shipped)
- `.github/dependabot.yml`: weekly grouped PRs for `gomod` and `github-actions`, 7-day cooldown (security excepted), conventional-commit prefixes (`build:`, `ci:`), each gated by CI.
- `.lefthook.yml`: pre-commit (golangci-lint fmt --diff, golangci-lint run, shellcheck, actionlint, zizmor, detect-secrets) and pre-push (lint, race tests, govulncheck).

## Acceptance criteria
- [x] `dependabot.yml` well-formed (gomod + github-actions, grouped, cooldown)
- [x] `.lefthook.yml` commands match `make check`'s tools
- [ ] `lefthook install` run in the repo — pending [[F11 Publish to GitHub]] (needs `.git`); also needs `detect-secrets` on PATH

## Outcome
Shipped. Note from tooling verification: the `detect-secrets` pre-commit hook needs `detect-secrets` installed locally (a documented prerequisite), and lefthook can only be installed once the project is a git repo.

## Related
- [[F07 Multi-OS CI pipeline]] · [[F11 Publish to GitHub]] · [[Roadmap]]
