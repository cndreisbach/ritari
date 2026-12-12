---
type: idea
title: Ritari dream skill
description: "A skill that consolidates the knowledge base: merges redundant notes, condenses overgrown ones, and archives what they replace."
tags: [skills, consolidation, lifecycle]
sources:
  - id: "1"
    resource: https://github.com/cndreisbach/ritari/issues/23
    title: GitHub issue 23
  - id: "2"
    resource: Clinton, development session 2026-12-01
  - id: "3"
    resource: https://github.com/anothervct/agent-dream/blob/main/skills/dream/SKILL.md
    title: anothervct/agent-dream
  - id: "4"
    resource: https://arlabs.tech/skills/dream
    title: AR Labs, Dream
  - id: "5"
    resource: https://clawhub.ai/ahaaiclub/skills/agent-dream
    title: ahaaiclub, Agent Dream
  - id: "6"
    resource: https://docs.openclaw.ai/concepts/dreaming
    title: OpenClaw, Dreaming
  - id: "7"
    resource: https://github.com/cndreisbach/ritari/releases/tag/v6.0.0
    title: v6.0.0
generated: {by: human:cndreisbach, at: 2026-12-12T15:19:49Z}
priority: high
state: done
---

A skill that consolidates the knowledge base the way the "dream" skills in other
agents do: it finds redundant or overgrown notes, writes fewer and more concise
notes that describe the current state and what comes next, and archives what they
replace (GitHub issue 23).

`ritari-reflect` turns daily notes into typed notes and only ever adds. A dream
goes one step further, from typed notes to fewer, better typed notes, so it
rewrites, merges, and archives. The CLI comes first: merge, survey, and archive
subdirectories make the skill safe and cheap to run.

# Shape

Rename `ritari-reflect` to `ritari-dream` with two depths, rather than adding a
fourth skill that competes with it for "consolidate":

- **Light** (end of session): today's reflect workflow, from daily notes to typed notes.
- **Deep** (weekly, or when asked to dream): the consolidation pass below.

This revisits [Skill set after routing review](/decisions/skill-set-after-routing-review.md),
rewrites spec §11, and needs a retired-skill entry so `rit install skills --cleanup`
removes `ritari-reflect`.

# Deep pass

1. **Gate and window.** Find the last dream (a `dream:` observation on a daily
   note: `rit search --category dream --include-daily`). If the bundle is a git
   repo, start from a clean tree so the dream is one reviewable diff.
2. **Light pass.** Promote recent daily notes, as reflect does now.
3. **Survey.** `rit survey` (or, until it exists, `lint`, the directory indexes,
   done tasks and ideas still in search, shared tags). Pick at most five clusters
   that pass three gates: the topic recurs across notes, it is durable, and nothing
   already covers it.
4. **Consolidate each cluster.** Read every note in full. Write one note in the
   present tense (what is true, what was decided, what is open), carrying sources
   over. Merge with `rit note merge`, or write the new note, add `superseded_by`
   to each replaced note, and archive it. Condense an overgrown note in place with
   `note edit --op replace_section --section Observations`.
5. **Connect.** Add relations between related notes that aren't linked.
6. **Record.** Daily narrative, `dream:` observations, and `open-thread:` lines
   for the next dream; then `rit lint`.

# Rules

- Never rewrite daily notes.
- Never merge decisions: supersede and link them, so a settled choice isn't reopened.
- Only propose changes to `human-reviewed` notes; rewriting one makes its verification stale.
- Cap clusters and archives per run.
- With a person present, show the plan (which note survives, which are archived)
  and apply it on approval. A scheduled run does only additive work (promotion,
  relations) and writes its proposals to the daily note for the next attended
  dream: two-pass archiving without markers in the notes.

# Left out on purpose

Emotional salience tagging and dream narratives, self-reflection about the
relationship with the user, numeric scoring weights (yes/no gates are more
reliable), backup files (git does this), and a separate dream diary (daily notes
do this).

# Observations
- [idea] Rename ritari-reflect to ritari-dream with a light pass (daily notes to typed notes) and a deep pass (typed notes to fewer, better ones) [^1] [^2]
- [decision] Build the CLI support first (note merge, rit survey, archive subdirectories), then the skill [^1] [^2]
- [constraint] Never rewrite daily notes, never merge decisions (supersede and link), and only propose changes to human-reviewed notes [^1] [^2]
- [idea] A scheduled dream does only additive work and writes proposals to the daily note; archiving and rewrites wait for an attended run [^1] [^2]
- [idea] Rewrite notes forward-facing (current state, decisions, open threads); history stays in archived notes, sources, log.md, and git [^1] [^2]
- [context] ideas/skill-routing is an example: 20 observations of history, an open thread recorded twice, outcomes repeated in its decision note [^1] [^2]
- [fact] Condensing in place already works with note edit --op replace_section --section Observations, but provenance has to be carried by hand [^1] [^2]
- [context] Prior art splits into generative dreaming (affect-weighted narratives that save nothing) and consolidation dreaming (orient, gather, consolidate, prune) [^3] [^4] [^5] [^6]
- [idea] Borrowed — recurrence across notes as the gate, a cheap survey before deep reads, decisions banked, deletion only on a second pass, a run budget, a record the next dream reads [^3] [^4] [^5] [^6]
- [idea] Borrowed from generative dreaming — association: link notes that share themes but aren't linked [^3] [^4] [^5] [^6]
- [outcome] All three CLI prerequisites shipped: archive subdirectories (v5.0.0), note merge and delete --redirect-to (v5.1.0), rit survey (v5.2.0) [^2]
- [outcome] Clinton chose to rename ritari-reflect to ritari-dream, resolving the open thread [^2]
- [outcome] First deep pass over this kb (2026-12-01): 3 notes condensed, 8 settled threads closed, 9 notes archived; survey went from 21 findings to 7 [^2]
- [outcome] Both CLI annoyances from the first dream are fixed: note edit --op remove_observation closes one observation by its --obs text, and replace_section writes Observations and Relations without a blank line under the heading [^2]
- [state] done [^7]
- [outcome] Shipped in v6.0.0 (2026-12-01): ritari-dream replaces ritari-reflect in internal/skills, with the light pass in SKILL.md and the deep pass in references/deep.md [^7]
- [fact] On 2026-12-12 the Homebrew rit on PATH was 4.3.0, missing remove_observation and other recent ops; Clinton upgraded it during the session, so check rit version before relying on a newer op [^7]

# Relations
- part_of [Roadmap](/projects/roadmap.md)
- depends_on [Note merge and delete with redirect](/ideas/archive/note-merge-and-delete-with-redirect.md)
- depends_on [Archive into a subdirectory](/ideas/archive/archive-into-a-subdirectory.md)
- depends_on [rit survey](/ideas/archive/rit-survey.md)
- revisits [Skill set after routing review](/decisions/skill-set-after-routing-review.md)
- relates_to [Provenance and lifecycle lint rules](/ideas/provenance-and-lifecycle-lint-rules.md)
- decided_by [ritari-dream replaces ritari-reflect](/decisions/ritari-dream-replaces-ritari-reflect.md)

[^1]: [GitHub issue 23](https://github.com/cndreisbach/ritari/issues/23)
[^2]: Clinton, development session 2026-12-01
[^3]: [anothervct/agent-dream](https://github.com/anothervct/agent-dream/blob/main/skills/dream/SKILL.md)
[^4]: [AR Labs, Dream](https://arlabs.tech/skills/dream)
[^5]: [ahaaiclub, Agent Dream](https://clawhub.ai/ahaaiclub/skills/agent-dream)
[^6]: [OpenClaw, Dreaming](https://docs.openclaw.ai/concepts/dreaming)
[^7]: [v6.0.0](https://github.com/cndreisbach/ritari/releases/tag/v6.0.0)
