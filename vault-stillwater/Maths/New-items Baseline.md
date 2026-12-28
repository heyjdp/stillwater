---
title: New-items Baseline
tags:
  - maths
  - ui
created: 2026-12-17
---

# New-items Baseline

The blue ball marks a feed with **unread posts**. That breaks into two parts: posts that arrived *since you last looked* (the **baseline** logic, `Feed.HasNew`, a small piece of interval logic over item timestamps), and posts that are simply *still unread* whenever they arrived (`Feed.HasUnread`). The rail shows the ball for either — see [[Refresh and Lifecycle]]. The baseline logic is the more interesting half and is derived below.

## Definitions

For the app and a feed $f$:

- $B$ — the **baseline**: `App.Baseline`, set to the stored `LastActive` at launch and on each foreground event, captured *before* `LastActive` is advanced to the current time.
- $v_f$ — the feed's `LastViewed`: when the user last selected $f$ in the rail (zero if never).
- For each item $i$ of $f$: its first-seen time $s_i$ (`FirstSeen`, set by `Merge` when the GUID is first seen) and a read flag $r_i$.

The threshold for "new" is the later of the baseline and when you last opened that feed:

$$
\theta_f = \max(B,\; v_f)
$$

A feed shows the ball iff it has an unread item first seen strictly after that threshold:

$$
\operatorname{HasNew}(f) \;=\; \exists\, i \in f : \big(\lnot r_i\big)\,\land\,\big(s_i > \theta_f\big)
$$

The plainer companion is "any unread post at all":

$$
\operatorname{HasUnread}(f) \;=\; \exists\, i \in f : \lnot r_i
$$

and the **ball the rail actually shows** is the union of the two:

$$
\operatorname{Ball}(f) \;=\; \operatorname{HasNew}(f) \,\lor\, \operatorname{HasUnread}(f) \;=\; \operatorname{HasUnread}(f)
$$

since every item counted by $\operatorname{HasNew}$ is also unread, so $\operatorname{HasNew} \subseteq \operatorname{HasUnread}$. Keeping both terms in the code documents the intent ("new since your visit, or anything unread"); mathematically the ball reduces to *has any unread post*.

Opening a post sets $r_i \leftarrow \text{true}$, removing it from both sets. Selecting the feed sets $v_f \leftarrow \tau$ (now), which pushes $\theta_f$ to the present and empties the $\operatorname{HasNew}$ set — but the ball stays while unread posts remain, and clears only once they are all read.

## Why $\max(B, v_f)$

Using the later of the two timestamps means **both** conditions must hold for the ball to show: the item arrived after you last brought the app forward *and* after you last looked at this specific feed. Either action alone is enough to clear it.

```mermaid
timeline
    title One feed's HasNew window (the baseline half of the ball)
    Launch / foreground : B — baseline captured
    You open the feed : v_f set
    Post P1 first seen : s_1, unread
    Post P2 first seen : s_2, unread → HasNew TRUE (s > max(B, v_f))
    You select the feed : v_f = now (HasNew FALSE, but ball stays if posts remain unread)
    You read the posts : all r_i = true → ball OFF
```

## Decision table (the `HasNew` half)

| unread $\lnot r_i$ | $s_i > B$ | $s_i > v_f$ | counts as $\operatorname{HasNew}$? |
|:---:|:---:|:---:|:---:|
| no | — | — | no (read) |
| yes | no | — | no (seen before you last looked) |
| yes | yes | no | no (you've viewed the feed since) |
| yes | yes | yes | **yes** |

Any row with the first column "yes" (unread) lights the rail ball via $\operatorname{HasUnread}$, whatever the other columns say; the table above only decides the narrower $\operatorname{HasNew}$ sub-signal.

> [!note] The ball is a flag, not a count
> $\operatorname{Ball}$ is a boolean — "does this feed have unread posts?" It is independent of the muted "N unread" total in the grid header, which counts every unread item in the current view. The ball answers "anything to read here?"; the header answers "how much?".

## Related
- [[Refresh and Lifecycle]]
- [[Ranking Model]]
- [[Architecture Overview]]
