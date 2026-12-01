---
type: task
title: Write the ritari-dream skill
description: "Replace ritari-reflect with ritari-dream: a light pass from daily notes and a deep pass that surveys, merges, condenses, and archives."
sources:
  - id: "1"
    resource: Clinton, development session 2026-12-01
generated: {by: claude-code, at: 2026-12-01T18:32:12Z}
priority: high
state: open
---

# Steps

- [x] SKILL.md with the light pass and when to run each pass
- [x] references/deep.md with the deep pass
- [x] Retire ritari-reflect; update the ritari skill and daily reference
- [x] Spec §11, README, tests

# Observations
- [state] open [^1]
- [context] The deep pass uses rit survey, rit note merge, note edit replace_section, and archive subdirectories, all shipped in v5.0.0 to v5.2.0 [^1]
- [decision] Release the rename as a breaking change (v6.0.0), as the earlier skill consolidation was [^1]
- [outcome] Implemented on claude/amazing-wright-q68woy; all checks clean [^1]
- [next-step] Clinton reviews; open a PR when asked. A first deep pass over this kb would test the skill [^1]

# Relations
- implements [Ritari dream skill](/ideas/ritari-dream-skill.md)
- decided_by [ritari-dream replaces ritari-reflect](/decisions/ritari-dream-replaces-ritari-reflect.md)

[^1]: Clinton, development session 2026-12-01
