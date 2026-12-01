---
type: decision
title: rit survey is a command, not lint rules
description: Consolidation candidates come from a read-only rit survey command with four kinds, not from new lint warnings.
tags: [survey, consolidation]
sources:
  - id: "1"
    resource: Clinton, development session 2026-12-01
generated: {by: claude-code, at: 2026-12-01T18:22:57Z}
---

# Observations
- [decision] survey is its own read-only command; lint stays about conformance and hygiene of single notes, survey ranks candidates across the bundle for an agent to judge [^1]
- [decision] Four kinds — similar (same-type clusters), overgrown (15+ observations), finished (state done or rejected, not archived), stale (open threads on notes unchanged for 30+ days) [^1]
- [decision] Similarity is a weighted Jaccard index of title words (weight 2), tags, and link targets (weight 1 each), plus 1 when the notes link to each other; pairs at 50% or more cluster [^1]
- [decision] A feature on more than max(5, 10% of notes) is dropped, so hubs like the roadmap and its tag do not make every idea similar [^1]
- [context] On this kb nothing reaches 50% after dropping the roadmap tag; the strongest pair, the two lint-rule ideas, scores 35% [^1]
- [constraint] No stemming, as in search: 'skills' and 'skill' are different words [^1]

# Relations
- decides [rit survey](/ideas/archive/rit-survey.md)
- supports [Ritari dream skill](/ideas/ritari-dream-skill.md)

[^1]: Clinton, development session 2026-12-01
