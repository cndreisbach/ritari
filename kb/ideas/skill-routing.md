---
type: idea
title: Skill routing
description: Collapsed seven overlapping skills into three (now ritari, ritari-ingest, ritari-dream); one measurement thread remains.
tags: [skills, routing, agents]
sources:
  - id: "1"
    resource: Clinton, development session 2026-10-18
  - id: "2"
    resource: Clinton, development session 2026-10-19
  - id: "3"
    resource: skill-usage report, Clinton's transcripts, 2026-10-19
  - id: "4"
    resource: Clinton, development session 2026-10-31
  - id: "5"
    resource: Clinton, development session 2026-12-01
generated: {by: claude-code, at: 2026-12-01T18:43:08Z}
state: done
---

# Observations

- [idea] Collapse the seven skills, whose descriptions overlapped and competed for the same requests, into fewer distinct ones so the model routes reliably [^1]
- [constraint] Agent Skills implementations advertise only a skill's name and description, and the description alone decides whether it loads; every advertised skill competes for the same requests [^1]
- [constraint] Shipped skills stay portable (they install to ~/.agents/skills for any Agent Skills implementation), so no agent-specific frontmatter such as disable-model-invocation [^1]
- [risk] A reference file loads only when the agent reads it, so each SKILL.md must say when to read which file [^1] [^4]
- [context] The first skill-usage run (7 Claude Code and 2 Pi sessions, mostly Ritari development) saw one model-routed skill load and about 300 rit calls, so AGENTS.md and user instructions drive rit use more than skill descriptions [^3]
- [context] No session read the daily note in its first 10 tool calls, so start-of-session continuity does not happen on its own [^3]
- [outcome] Shipped three skills (ritari with references/writing.md, tasks.md, daily.md and lint.md; ritari-ingest; ritari-reflect), spec §11 rewritten, and a test that each SKILL.md names its references; rit install skills reports outdated and retired ritari-* skills and removes retired ones with --cleanup [^4]
- [outcome] Session start and end moved out of routing into project-scoped hooks from rit install hooks, which run rit brief [^4]
- [outcome] ritari-reflect was renamed ritari-dream in place, keeping three skills [^5]
- [open-thread] Rerun mise run skill-usage with --skip-project ritari to measure routing outside Ritari development [^3] [^4]

# Relations
- part_of [Roadmap](/projects/roadmap.md)
- decided_by [Skill set after routing review](/decisions/skill-set-after-routing-review.md)
- relates_to [ritari-dream replaces ritari-reflect](/decisions/ritari-dream-replaces-ritari-reflect.md)

[^1]: Clinton, development session 2026-10-18
[^2]: Clinton, development session 2026-10-19
[^3]: skill-usage report, Clinton's transcripts, 2026-10-19
[^4]: Clinton, development session 2026-10-31
[^5]: Clinton, development session 2026-12-01
