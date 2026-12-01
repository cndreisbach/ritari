---
type: decision
title: Archiving moves notes into archive subdirectories
description: note archive moves a note to <dir>/archive/, released as a breaking change; collisions are errors and writes skip archived notes.
tags: [archive, lifecycle, breaking]
sources:
  - id: "1"
    resource: Clinton, development session 2026-12-01
generated: {by: claude-code, at: 2026-12-01T17:19:28Z}
---

# Observations
- [decision] note archive moves <dir>/<slug> to <dir>/archive/<slug> and unarchive moves it back; daily notes archive in place [^1]
- [decision] Release it as a breaking change (v5), since archiving now changes a note's ID [^1]
- [decision] Archiving onto an existing archive/<slug> is an error, not a suffixed name [^1]
- [decision] note write's existing-note lookup skips archived notes, so a new note can reuse a retired title [^1]
- [decision] Title resolution prefers live notes, and a missing <dir>/<slug> falls back to <dir>/archive/<slug> [^1]

# Relations
- decides [Archive into a subdirectory](/ideas/archive/archive-into-a-subdirectory.md)
- supports [Ritari dream skill](/ideas/ritari-dream-skill.md)

[^1]: Clinton, development session 2026-12-01
