---
name: ritari-dream
description: Consolidate Ritari memory. The light pass promotes recent daily notes into durable typed notes; the deep pass merges notes on the same topic, condenses overgrown ones, and archives what is finished or superseded. Use when asked to dream, reflect, consolidate, compact, or deduplicate memory, or to review recent work, and when a scheduled dream or reflection runs.
---

# Dreaming: consolidating Ritari memory

Daily notes accumulate the raw record, and typed notes accumulate facts one
write at a time. Dreaming turns both into memory a future session can use
quickly. This builds on the `ritari` skill; its references are in
`../ritari/references/` from this file.

A dream has two depths:

| Pass | What it does | When |
| --- | --- | --- |
| **Light** | Promotes what will still matter from recent daily notes onto typed notes. Only adds. | End of a working session; after a context compaction; daily on a schedule. |
| **Deep** | Runs a light pass, then merges notes on the same topic, condenses overgrown ones, and archives what is finished or superseded. | Weekly, when asked to dream, or when `rit survey` lists candidates. |

Before a deep pass, read `references/deep.md` (next to this file). A light pass
needs only what follows.

## Light pass

1. **Gather**
   - `rit recent --limit 30`
   - the last few days (`rit brief --days 7`, then `rit daily 2026-07-28` for a whole note, `rit ls daily`)
   - open threads: `rit search --category open-thread --include-daily`
   - active tasks: `rit search --type task --meta 'state=open|blocked'`
2. **Evaluate** each candidate: *will this still be true next month?* Durability,
   not importance — an urgent bug that's fixed by tomorrow doesn't belong; a
   quiet preference the user stated once does.
3. **Promote** durable facts as observations on **typed** notes (person,
   project, decision, preference — not another daily note):
   - search first, and add to the existing note (writes are additive);
   - cite the day: `--source "Daily note 2026-07-29 /daily/2026-07-29.md"`.
4. **Log** it in today's note:
   `rit daily --note "Dreamed (light) over 07-27..07-29: promoted 4 facts to people/ana-ruiz and decisions/auth-uses-jwt."`

### Resolving open threads

When a thread from an earlier day has been settled, record the outcome where it
belongs (often a decision note), and mention it in today's narrative so the
thread visibly closes. If the thread is an `open-thread` observation on a typed
note, remove that line once the outcome is recorded, or it keeps showing up as
open:

```
rit note edit <id> --op find_replace --find="- [open-thread] <the line as written>
" --content=""
```

Include the line's newline in `--find` so no blank line is left. A thread on a
daily note stays where it is (see below).

## Never rewrite daily notes

Daily notes are the raw record. Don't edit past days to tidy them or move facts
out — promote by *adding* to typed notes and leave the day as it was. This holds
in a deep pass too.

## Guidelines

- Distil: one fact per observation, in your own words.
- Be selective: most of a day doesn't need promoting.
- Prefer updating an existing note over creating a new one. When two notes
  already cover the same thing, propose merging them
  (`rit note merge <from> <into>`); `rit survey` lists candidates.
- Flag uncertainty: "(inferred)", "(unconfirmed)".
- Archive what is superseded (`rit note archive`) instead of leaving
  contradictions in search.
- Run `rit lint` occasionally and handle findings (read the `ritari` skill's
  `references/lint.md` first).
