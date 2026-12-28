---
id: F06
title: Upgrade off reachable CVEs
aliases:
  - F06
tags:
  - fix
  - security
severity: critical
status: done
phase: 1
area: security
review_finding: "#6"
files:
  - go.mod
  - go.sum
created: 2026-12-17
---

# F06: Upgrade off reachable CVEs

## Problem
`govulncheck` reported **7 vulnerabilities in `golang.org/x/image@v0.24.0` that this code can reach** — notably an OOM from a malicious TIFF IFD offset, reached via `fetch.Client.Image` → `image.Decode`, and via `canvas.Image` resize in the UI.

## Impact
A hostile feed could serve a crafted image and trigger an out-of-memory condition in the reader — an attacker-controlled input path, so this is the most serious finding.

## Fix (as shipped)
`go get golang.org/x/image@latest golang.org/x/net@latest` + `go mod tidy`:
- `golang.org/x/image` v0.24.0 → **v0.49.0** (fixed in v0.38.0)
- `golang.org/x/net` v0.63.0 → **v0.65.0**
- transitively `x/sys`, `x/text` bumped.

## Acceptance criteria
- [x] `govulncheck ./...` reports **no vulnerabilities**
- [x] `go build`, `go vet`, `go test -race` all pass on the new versions
- [x] `go.mod`/`go.sum` tidy and verified

## Outcome
Shipped; tooling verification confirmed `x/image v0.49.0`, `x/net v0.65.0` and a clean scan. The weekly CI `vuln` job ([[F07 Multi-OS CI pipeline]]) will catch future advisories.

## Related
- [[F07 Multi-OS CI pipeline]] · [[2026-12-17 Quality Uplift]] · [[Roadmap]]
