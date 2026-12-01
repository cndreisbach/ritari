---
type: task
title: Implement note merge and delete redirect
description: Add rit note merge <from> <into> and rit note delete --redirect-to, with spec, skill, and test changes.
sources:
  - id: "1"
    resource: Clinton, development session 2026-12-01
generated: {by: claude-code, at: 2026-12-01T18:22:57Z}
archived: true
priority: high
state: done
---

# Steps

- [x] Shared link redirection (inbound links and source resources from one note to another)
- [x] note delete --redirect-to
- [x] note merge: sources, observations, relations, prose, tags; self-relations dropped
- [x] Log Merge event and daily Touched "merged into"
- [x] CLI command and output, --dry-run
- [x] Unit and acceptance tests
- [x] Spec, skills, README

# Observations
- [state] open [^1]
- [context] Branch claude/amazing-wright-q68woy, restarted from main after PR 27 merged [^1]
- [context] note.AddSources allocates one source at a time, so each from-source maps to an into-source id; MergeBody then unions refs on duplicate observation lines [^1]
- [context] Spec places merge in §9.10 with archive and delete, to avoid renumbering §9 [^1]
- [outcome] Implemented on claude/amazing-wright-q68woy as feat(bundle); gofmt, vet, go test with okflint required, and golangci-lint are clean [^1]
- [decision] A redirected link whose text was the old note's title takes the new title, and relation lines that then repeat exactly collapse into one [^1]
- [decision] Merging a live note into an archived one is refused; restore the target first [^1]
- [decision] delete's broke_links_in stays graph-based; --redirect-to also rewrites notes that cite the deleted note only as a source [^1]
- [next-step] Clinton reviews; open a PR when asked. Then rit survey, then the ritari-dream skill [^1]
- [outcome] Opened PR 28 https://github.com/cndreisbach/ritari/pull/28 [^1]
- [next-step] Review and merge PR 28 (releases v5.1.0), then mark this task and the merge idea done [^1]
- [state] done [^1]
- [outcome] PR 28 merged into main (v5.1.0) [^1]

# Relations
- implements [Note merge and delete with redirect](/ideas/archive/note-merge-and-delete-with-redirect.md)
- decided_by [Note merge deletes the merged note and keeps its prose](/decisions/note-merge-deletes-the-merged-note-and-keeps-its-prose.md)

[^1]: Clinton, development session 2026-12-01
