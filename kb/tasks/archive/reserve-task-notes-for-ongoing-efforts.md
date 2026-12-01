---
type: task
title: Reserve task notes for ongoing efforts
description: Change the skill guidance so task notes are for ongoing efforts that need resumption context, per GitHub issue 12.
sources:
  - id: "1"
    resource: https://github.com/cndreisbach/ritari/issues/12
    title: GitHub issue 12
  - id: "2"
    resource: https://github.com/cndreisbach/ritari/pull/14
    title: PR 14
  - id: "3"
    resource: /daily/2026-11-06.md
    title: Daily note 2026-11-06
generated: {by: claude-code, at: 2026-12-01T18:43:52Z}
archived: true
priority: medium
state: done
---

# Steps

- [x] Update the ritari SKILL.md
- [x] Update references/tasks.md, daily.md, and writing.md
- [x] Update spec section 11
- [x] Run the checks
- [x] Commit and open a PR

# Observations
- [state] open [^1]
- [context] The skills count tool calls, delegation, and approval checkpoints as steps, so routine one-off requests get task notes [^1]
- [next-step] Update SKILL.md, the tasks, daily, and writing references, and spec section 11 [^1]
- [next-step] Commit fix/task-note-threshold and open a PR that closes issue 12
- [state] done [^2]
- [outcome] Merged in PR 14, which closed issue 12 [^2]
- [outcome] AGENTS.md, README.md, and the ritari-ingest action-items rule adopted the threshold too, at Clinton's request [^3]

# Relations
- implements [Task notes are for ongoing efforts](/decisions/task-notes-are-for-ongoing-efforts.md)

[^1]: [GitHub issue 12](https://github.com/cndreisbach/ritari/issues/12)
[^2]: [PR 14](https://github.com/cndreisbach/ritari/pull/14)
[^3]: [Daily note 2026-11-06](/daily/2026-11-06.md)
