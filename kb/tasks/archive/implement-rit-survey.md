---
type: task
title: Implement rit survey
description: Add the read-only rit survey command that lists consolidation candidates for the dream skill.
sources:
  - id: "1"
    resource: Clinton, development session 2026-12-01
generated: {by: claude-code, at: 2026-12-01T18:29:08Z}
archived: true
priority: medium
state: done
---

# Observations
- [state] open [^1]
- [outcome] Implemented on claude/amazing-wright-q68woy as internal/survey and rit survey, with spec §9.24, skill mentions, unit and acceptance tests; all checks clean [^1]
- [next-step] Clinton reviews; open a PR when asked. Then the ritari-dream skill [^1]
- [outcome] Opened PR 29 https://github.com/cndreisbach/ritari/pull/29 [^1]
- [next-step] Review and merge PR 29 (releases v5.2.0), then mark this task and the rit survey idea done and start the ritari-dream skill [^1]
- [state] done [^1]
- [outcome] PR 29 merged into main (v5.2.0) [^1]

# Relations
- implements [rit survey](/ideas/archive/rit-survey.md)
- decided_by [rit survey is a command, not lint rules](/decisions/rit-survey-is-a-command-not-lint-rules.md)

[^1]: Clinton, development session 2026-12-01
