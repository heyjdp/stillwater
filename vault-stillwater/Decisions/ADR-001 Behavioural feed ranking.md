---
title: "ADR-001: Behavioural feed ranking"
tags:
  - decision
  - ranking
status: accepted
date: 2026-12-17
supersedes: 
aliases:
  - ADR-001
---

# ADR-001: Behavioural feed ranking

## Status
**Accepted** and implemented in `internal/store/store.go` (`Score`, `Ordered`, `decay`). The maths is worked out in [[Ranking Model]].

## Context

The product spec asks that, within a category, feeds be ordered by "how likely the user is to read them, learned from past behaviour" — not alphabetically and not by recency of posting. The rail is two icons wide with no labels, so the ordering is the only affordance for "your most-read feeds are near the top". Constraints:

- No server, no account, no telemetry — the signal must come from local use only.
- The store is plain JSON and must stay small and human-readable.
- Ordering is recomputed on every rail build, so scoring must be cheap.

## Decision

Score each feed from its **open events** (one logged whenever the user opens a post from it) with an exponential time-decay, plus a short-lived boost for newly-added feeds:

$$
\operatorname{Score}(f) = \sum_{i} 2^{-(\tau - t_i)/H} + B\cdot 2^{-(\tau - t_{\text{add}})/H_{\text{new}}}
$$

with $H = 14$ days, $B = 1$, $H_{\text{new}} = 3$ days. Feeds sort by score descending, ties alphabetically; categories A–Z with Uncategorised last.

```mermaid
flowchart LR
    Open["User opens a post"] --> Ev["append OpenEvent{feed, at}"]
    Ev --> Store["store.Opens (≤2000)"]
    Store --> Score["Score(f, now):<br/>Σ decay(now−at, 14d)"]
    Add["Feed added"] --> Boost["+ 1·decay(now−added, 3d)"]
    Score --> Ord["Ordered(): group by category,<br/>sort by score, ties A–Z"]
    Boost --> Ord
```

## Consequences

**Positive**
- Feeds you read often and recently rise; feeds you've drifted from sink — with no explicit configuration.
- A brand-new feed is visible immediately (boost) but yields to real behaviour within a week or two.
- Cheap: one pass over the open log per feed; the decay sum is a few dozen `math.Pow` calls even for a heavy reader.
- Fully local and private; the whole signal is a list of `{feed, time}` pairs in `state.json`.

**Negative**
- Cold start: with no opens and no recent add, feeds in a category fall back to alphabetical — acceptable, and the boost covers the just-added case.
- "Opened a post" is a coarse proxy for "wanted to read it"; a mis-tap counts the same as a long read. Dwell time is not tracked (and would complicate the model and the privacy story).
- The order shifts under the user as they read. Mitigated by only recomputing on rail rebuild / grid return, not continuously.

**Neutral**
- Tunables ($H$, $B$, $H_{\text{new}}$) are compile-time constants, not user settings — intentional, to keep the UI quiet.

## Alternatives considered

| Option | Why not |
|---|---|
| Alphabetical only | Ignores the spec's "likely to read" requirement; buries favourites |
| Most-recent-post first | Rewards noisy feeds, not wanted ones; a daily feed always beats a weekly favourite |
| Unread count descending | Rewards feeds you *don't* read (unread piles up); opposite of intent |
| Linear recency window (e.g. opens in last 30 days) | A hard cutoff is jumpy at the boundary; exponential decay is smooth and needs no window |
| Learned model (logistic regression on features) | No training data, no server; over-engineered for a single-user desktop app |

## Related
- [[Ranking Model]]
- [[Architecture Overview]]
