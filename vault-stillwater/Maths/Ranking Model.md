---
title: Ranking Model
tags:
  - maths
  - ranking
created: 2026-12-17
---

# Ranking Model

Within a category, feeds are ordered by how likely you are to read them next. The estimate is a sum of exponentially-decaying "opens" plus a fading boost for newly-added feeds. It is deliberately simple — no training, no features beyond *when you opened posts* — and its tunables sit at the top of `internal/store/store.go`. The decision is recorded in [[ADR-001 Behavioural feed ranking]].

## Decay kernel

Every contribution decays by half-life. For an age $a \ge 0$ and half-life $h$,

$$
\operatorname{decay}(a, h) = \left(\tfrac{1}{2}\right)^{a/h} = 2^{-a/h}
$$

implemented as `math.Pow(0.5, a/h)` with $a$ clamped to $\ge 0$ (a future-dated timestamp counts as "now"). Equivalently it is an exponential with rate $\lambda = \ln 2 / h$:

$$
2^{-a/h} = e^{-\lambda a}, \qquad \lambda = \frac{\ln 2}{h}
$$

so the contribution halves every $h$, and $\lambda$ is the continuous decay rate (per day).

## Score

Let a feed $f$ have open events at times $t_1,\dots,t_k$ and have been added at $t_{\text{add}}$. At the current time $\tau$,

$$
\operatorname{Score}(f) = \underbrace{\sum_{i=1}^{k} 2^{-(\tau - t_i)/H}}_{\text{reading history}} \;+\; \underbrace{B \cdot 2^{-(\tau - t_{\text{add}})/H_{\text{new}}}}_{\text{new-feed boost}}
$$

with the constants

| Symbol | Constant | Value |
|---|---|---|
| $H$ | `HalfLife` | 14 days |
| $B$ | `newFeedBoost` | 1.0 |
| $H_{\text{new}}$ | `newFeedHalfLife` | 3 days |

Feeds sort by $\operatorname{Score}$ descending; ties break alphabetically by title (case-folded). Categories sort A–Z with **Uncategorised** forced last.

### Reading the two terms

- **History term.** Each past open starts at weight $1$ and halves every 14 days. A feed you open often, recently, accumulates a high score; one you've drifted from decays back toward $0$. A single open exactly one half-life ago contributes $2^{-1} = 0.5$ — this is what `TestOldOpensDecay` checks.
- **Boost term.** A newly-added feed starts at $B = 1$ (as if it had one very recent open) and fades with a *shorter* 3-day half-life, so it is visible in the rail immediately but yields to real reading behaviour within a week or two.

## Boost vs. history half-lives

```mermaid
%%{init: {"themeVariables": {"xyChart": {"backgroundColor": "transparent", "plotColorPalette": "#2f7ad6, #30a46c"}}}}%%
xychart-beta
    title "Weight of one contribution vs. age (days)"
    x-axis "age (days)" [0, 3, 6, 9, 14, 21, 28, 42]
    y-axis "weight" 0 --> 1
    line [1, 0.5, 0.25, 0.125, 0.031, 0.0078, 0.002, 0.00012]
    line [1, 0.862, 0.742, 0.64, 0.5, 0.354, 0.25, 0.125]
```

<span style="color:#2f7ad6">■</span> new-feed boost, $H_{\text{new}} = 3\,\text{d}$ · <span style="color:#30a46c">■</span> one open, $H = 14\,\text{d}$. The boost is strong at first but has decayed to $2^{-14/3} \approx 0.039$ by the time a 14-day-old open is still worth $0.5$.

## Worked example

Feed A: three opens 0, 24 and 48 hours ago. Feed B: added 2 days ago, never opened.

$$
\operatorname{Score}(A) = 2^{0} + 2^{-1/14} + 2^{-2/14} \approx 1 + 0.952 + 0.906 = 2.86
$$
$$
\operatorname{Score}(B) = 1 \cdot 2^{-2/3} \approx 0.63
$$

So A ranks above B — but if A isn't opened again, in four weeks its score falls to $\approx 2.86 \cdot 2^{-28/14} = 0.71$, and a fresh boost or a couple of opens on B would overtake it.

> [!note] Bounds
> Only the most recent `maxOpenEvents = 2000` opens are kept across the whole store (oldest dropped). Decay makes old opens negligible long before that limit bites, so trimming never changes the visible order.

## Related
- [[ADR-001 Behavioural feed ranking]]
- [[New-items Baseline]]
- [[F01 Restructure to cmd and internal]]
