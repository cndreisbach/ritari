---
type: decision
title: Note merge deletes the merged note and keeps its prose
description: rit note merge folds one note into another losslessly, redirects links, and deletes the merged-away note; delete --redirect-to ships with it.
tags: [merge, lifecycle]
sources:
  - id: "1"
    resource: Clinton, development session 2026-12-01
generated: {by: claude-code, at: 2026-12-01T18:09:22Z}
---

# Observations
- [decision] After merging, the merged-away note is deleted; its content lives in the target and links to it are redirected, so nothing breaks [^1]
- [decision] The merged-away note's prose is appended to the target's document under a heading with its title; the agent tidies it afterward [^1]
- [decision] Each observation keeps its own source citations, renumbered into the target's sources; duplicate observations merge their citations [^1]
- [decision] rit note delete --redirect-to <ref> ships in the same change, reusing merge's link redirection [^1]
- [decision] The target keeps its own title, type, description, and metadata; tags are unioned; verified entries are not carried over [^1]

# Relations
- decides [Note merge and delete with redirect](/ideas/archive/note-merge-and-delete-with-redirect.md)
- supports [Ritari dream skill](/ideas/ritari-dream-skill.md)

[^1]: Clinton, development session 2026-12-01
