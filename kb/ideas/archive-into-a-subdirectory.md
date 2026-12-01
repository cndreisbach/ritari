---
type: idea
title: Archive into a subdirectory
description: note archive moves a note into an archive/ subdirectory of its directory, so live notes are easy to browse.
tags: [lifecycle, archive, navigation]
sources:
  - id: "1"
    resource: Clinton, development session 2026-12-01
generated: {by: claude-code, at: 2026-12-01T18:01:10Z}
priority: high
state: done
---

`rit note archive` moves the note into an `archive/` subdirectory of the directory
it lives in, and `unarchive` moves it back, so a person browsing the bundle sees
live notes at the top of each type directory and retired ones one level down:
`ideas/foo.md` becomes `ideas/archive/foo.md`.

The `archived: true` flag stays the source of truth; the directory follows from it.
Archiving becomes a move plus the flag, so inbound links and source resources are
rewritten exactly as `rit note move` rewrites them today.

# What already works

- The tool reads concepts in nested directories (spec §3.1).
- Archived notes are exempt from `type-directory-mismatch` (§8).
- `note move` rewrites inbound links and source resources (§9.9).

# What has to change

- **Title resolution (§5.1).** When several notes match a title, the smallest ID
  wins, and `ideas/archive/foo` sorts before `ideas/foo`. Prefer live notes over
  archived ones, then the smallest ID.
- **ID fallback (§5.1).** A reference to `<dir>/<slug>` that no longer exists
  resolves to `<dir>/archive/<slug>`, so IDs remembered by agents, commit
  messages, and prose keep working.
- **Indexes (§6.1).** The parent index's `# Archived` list becomes one link to
  `<dir>/archive/index.md`. The archive index is headed "Archived <Parent>"
  rather than "Archive". Archive directories are left out of the root's
  `# Directories`, which would otherwise list a row of identical "Archive" entries.
- **Lint (§8).** A new `archive-location` warning: an archived note outside an
  `archive/` directory, or a live note inside one. The fix is mechanical (the move
  the message names), which also migrates existing bundles; this one has 12
  archived tasks.
- **Vocabulary (§4.5).** Reserve `archive` as a type directory name.
- **Results (§9.10).** `archive` and `unarchive` report the new `id` and `path`
  and the old ID; the log records the move.
- **Daily notes** archive in place: their directory is organized by date.
- Spec §3.1, §5.6, §9.10; the `ritari` skill, `references/writing.md`, and
  `references/lint.md`; `mise run archive-tasks` keeps working unchanged.

# Observations
- [idea] note archive moves <dir>/<slug>.md to <dir>/archive/<slug>.md and unarchive moves it back, rewriting links as note move does [^1]
- [constraint] Title resolution must prefer live notes, since ideas/archive/foo sorts before ideas/foo [^1]
- [idea] A reference to a missing <dir>/<slug> falls back to <dir>/archive/<slug>, so remembered IDs keep working [^1]
- [idea] The parent index links to the archive index instead of listing archived notes; the root index leaves archive directories out [^1]
- [idea] A lint rule, archive-location, with a mechanical move fix, migrates existing bundles (this one has 12 archived tasks) [^1]
- [decision] Daily notes archive in place [^1]
- [open-thread] Archiving now changes a note's ID; release it as a breaking change (v5) or as a feature? [^1]
- [open-thread] Archiving onto an existing archive/<slug>: refuse, or add a suffix? [^1]
- [open-thread] Should note write's title lookup skip archived notes, so a new note can reuse a retired title instead of adding to the archived one? [^1]
- [outcome] Clinton resolved the open threads: breaking change, collisions error, writes skip archived notes [^1]
- [outcome] Shipped in PR 27 (v5.0.0) [^1]

# Relations
- part_of [Roadmap](/projects/roadmap.md)
- relates_to [Allow nested type directories](/ideas/allow-nested-type-directories.md)
- supports [Ritari dream skill](/ideas/ritari-dream-skill.md)
- decided_by [Archiving moves notes into archive subdirectories](/decisions/archiving-moves-notes-into-archive-subdirectories.md)

[^1]: Clinton, development session 2026-12-01
