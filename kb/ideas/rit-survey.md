---
type: idea
title: rit survey
description: "A read-only command that maps where a knowledge base needs consolidating: clusters, overgrown notes, finished notes still live."
tags: [consolidation, search]
sources:
  - id: "1"
    resource: Clinton, development session 2026-12-01
  - id: "2"
    resource: https://arlabs.tech/skills/dream
    title: AR Labs, Dream
generated: {by: claude-code, at: 2026-12-01T18:29:08Z}
priority: medium
state: done
---

A read-only command that gives an agent (or a person) a compact map of where a
knowledge base needs consolidating, so a dream reads a page of candidates instead
of the whole bundle. The tool computes; the agent judges. Deterministic and
offline, like everything else in `rit`.

Candidate sections:

- **Clusters**: live notes that share tags, link neighbours, or title terms, with
  their sizes. Fragmented topics show up here.
- **Overgrown**: notes ranked by observation count, and notes with many
  `outcome`/`context` lines that read as history.
- **Finished but live**: notes whose `state` is `done` or `rejected` and that are
  not archived.
- **Old**: notes whose `generated.at` is long past, with open threads still on them.
- **Lint summary**: counts of `duplicate-title` and `orphan` findings.

Output follows §9.1: a header, then one document per finding.

# Observations
- [idea] rit survey lists clusters of related notes, overgrown notes, done or rejected notes still live, and old notes with open threads [^1] [^2]
- [constraint] Deterministic and offline; the tool computes candidates and the agent judges them [^1] [^2]
- [open-thread] A command of its own, or new lint rules (near-duplicate, overgrown)? [^1] [^2]
- [outcome] Resolved the open thread: a command of its own, not lint rules [^1]
- [outcome] Shipped in PR 29 (v5.2.0) [^1]

# Relations
- part_of [Roadmap](/projects/roadmap.md)
- supports [Ritari dream skill](/ideas/ritari-dream-skill.md)
- decided_by [rit survey is a command, not lint rules](/decisions/rit-survey-is-a-command-not-lint-rules.md)

[^1]: Clinton, development session 2026-12-01
[^2]: [AR Labs, Dream](https://arlabs.tech/skills/dream)
