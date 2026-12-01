---
type: task
title: Implement archive subdirectories
description: Make note archive move notes into <dir>/archive/, with resolution, write, index, lint, spec, and skill changes.
sources:
  - id: "1"
    resource: Clinton, development session 2026-12-01
generated: {by: claude-code, at: 2026-12-01T18:01:10Z}
archived: true
priority: high
state: done
---

# Steps

- [x] Resolution: live-first titles, archive/ fallback for a missing ID
- [x] Write lookup skips archived notes; error on an archived note at the target ID
- [x] Archive and unarchive move the note (collision errors, daily in place)
- [x] Indexes: archive dir index, parent link, root leaves archive dirs out
- [x] Reserve the archive dir name in ritari.yaml
- [x] Lint rule archive-location
- [x] CLI output for archive/unarchive
- [x] Unit and acceptance tests
- [x] Spec, skills, README, archive-tasks script
- [x] Migrate kb's archived tasks into tasks/archive

# Observations
- [state] open [^1]
- [context] Branch claude/amazing-wright-q68woy; ships as feat! (v5) with a BREAKING CHANGE footer [^1]
- [context] Move's core becomes a helper SetArchived calls; one Archive event with detail 'was <old id>' keeps daily # Touched right [^1]
- [constraint] An archived note at a write's target ID (legacy in-place layout) must make the write fail, not overwrite it [^1]
- [next-step] Implement bundle changes (resolve, write lookup, archive move, indexes), then vocab, lint, CLI output, tests, spec, skills [^1]
- [outcome] Implemented on claude/amazing-wright-q68woy as one breaking feat commit; gofmt, vet, go test with okflint required, and golangci-lint are clean [^1]
- [outcome] Migrated this kb's 12 archived tasks with the moves archive-location names; links in 13 notes followed them [^1]
- [decision] A daily refresh links a touched note that was archived since, via the archive fallback, keeping archived notes linked as the Touched decision requires [^1]
- [decision] A relation target written as a path or ID also falls back to archive/, so --rel to an old ID links the archived note [^1]
- [next-step] Clinton reviews the branch; open a PR only when asked [^1]
- [outcome] Opened PR 27 https://github.com/cndreisbach/ritari/pull/27 [^1]
- [next-step] Review and merge PR 27; merging releases v5.0.0, then mark this task and the Archive into a subdirectory idea done [^1]
- [state] done [^1]
- [outcome] PR 27 merged into main; the release workflow publishes it as v5.0.0 [^1]

# Relations
- implements [Archive into a subdirectory](/ideas/archive/archive-into-a-subdirectory.md)
- decided_by [Archiving moves notes into archive subdirectories](/decisions/archiving-moves-notes-into-archive-subdirectories.md)

[^1]: Clinton, development session 2026-12-01
