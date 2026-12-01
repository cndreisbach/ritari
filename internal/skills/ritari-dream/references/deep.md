# The deep pass

Read this before a deep pass. A light pass adds facts; a deep pass also
rewrites, merges, and archives, so it works in small steps the user can review.

The goal is fewer, clearer notes that say what is true **now**: what was
decided, what is open, and what comes next. History is not lost by condensing
it: the archive, each note's sources, `log.md`, and (if the knowledge base is in
git) the commit history keep it.

## 1. Gate and window

- Find the last dream: `rit search --category dream --include-daily`, and take
  the newest day it lists. Work from there to today.
- If the last deep pass was under a week ago and `rit recent` shows little
  since, a light pass is enough. Say so and stop.
- If the knowledge base is in a git repository, start from a clean working tree
  (`git status`), so the dream is one change the user can review.

## 2. Light pass

Run the light pass from `SKILL.md` first, so recent facts are on typed notes
before you judge them.

## 3. Survey

```
rit survey                 # similar, overgrown, finished, and stale notes
rit lint                   # duplicate titles, orphans, broken links
```

`rit survey --kind similar --min-similarity 35` finds looser groups when the
default finds none. Pick **at most five** groups to work on. A group earns a
place only if it passes all three gates:

1. **It recurs.** The topic is spread over two or more notes, or one note keeps
   being added to. A single note that is merely long is not enough.
2. **It is durable.** It will still matter next month.
3. **It is not already consolidated.** Nothing else in the bundle says it
   better.

## 4. Consolidate each group

Read every note in the group in full first (`rit note read <id>` for its
observations, sources, trust, and hash; `rit note view <id>` for the whole
file). Survey finds candidates; you decide.

| What you find | What to do |
| --- | --- |
| Two notes of the same type on one topic | `rit note merge <from> <into> --dry-run`, then without `--dry-run`. Keep the note with the better title and more inbound links as `into`. Then condense `into` (below). |
| A note grown long with history | Condense it in place (below). |
| A note whose `state` is `done` or `rejected` | Check that its outcome is recorded (an `outcome` observation, or a linked decision) and nothing in it is still open, then `rit note archive <id>`. |
| A stale open thread | Find out whether it was settled (search, later notes, the code). If so, record the outcome where it belongs and remove the thread (`--op remove_observation`); if not, leave it and list it in the record. |
| Related notes that don't link to each other | Add a relation: `rit note write --title "<A>" --rel "relates_to: <B>"`. |

### Condensing a note

1. `rit note read <id>` and note its `hash` and the sources each observation
   cites.
2. Write the observations as they should read now: one current fact per line,
   with the reusable categories (`decision`, `constraint`, `outcome`,
   `open-thread`, `next-step`, `context`). Collapse a run like *proposed X →
   accepted X → shipped X* into one `outcome` line. Keep every citation of the
   facts you fold together: `- [outcome] Shipped three skills in PR 6 [^1] [^4]`.
3. Replace the section, checking the hash:

   ```
   rit note edit <id> --op replace_section --section Observations \
     --expect-hash <hash> --dry-run --content - < observations.md
   ```

   Look at the result, then run it again without `--dry-run`.
4. Revise prose the same way with `--op replace_body` (see the `ritari` skill's
   `references/writing.md`). After a merge, fold the merged note's section into
   the text around it.
5. Update the description if the note's point changed:
   `rit note edit <id> --description "…"`.

## Rules

- **Never rewrite daily notes.** Read them; promote from them; leave them.
- **Never merge or condense away a decision.** A decision is a record of a
  choice made at a time. When a later choice replaces it, write the new
  decision with `--rel "supersedes: <Old decision>"` and archive the old one.
- **Ask before changing a note a person reviewed.** `rit note read` shows its
  trust; for `human-reviewed`, propose the change instead of making it.
- **Keep provenance.** Every condensed fact keeps the citations of the facts it
  replaced. Never cite the dream itself as a source.
- **Stay small.** At most five groups, and ask before archiving more than ten
  notes in one dream.
- **Don't invent.** A pattern you infer across notes is marked "(inferred)" and
  goes in the dream record, not into the notes as a fact.

## With a person, or on a schedule

- **When someone is there**, show the plan before changing anything: for each
  group, what you found, what you will do, which note survives, and what is
  archived. Use the harness's multiple-choice question tool if there is one,
  with "skip" for each group. Then apply what was approved.
- **When nobody is there** (a scheduled run), do only additive work: the light
  pass and new relations. Leave everything else as a proposal on today's note,
  where the next session's `rit brief` shows it:

  ```
  rit daily --obs "open-thread: Dream proposal: merge ideas/skill-routing-notes into ideas/skill-routing (same topic, 75% similar)"
  ```

  The next attended dream picks these up first.

## 5. Record the dream

Write what was done to today's note, then lint:

```
rit daily --note "Dreamed (deep) since 2026-07-22: merged 2 notes into decisions/auth-uses-jwt, condensed projects/api-v2, archived 3 done tasks." \
  --obs "dream: Merged decisions/jwt-notes into decisions/auth-uses-jwt" \
  --obs "dream: Archived tasks/ship-v1, tasks/fix-login, tasks/rotate-keys" \
  --obs "open-thread: Next dream: check whether the token-expiry thread on projects/api-v2 was settled"
rit lint
```

The `dream:` observations are how the next dream finds this one. If the
knowledge base is in git, commit the dream as one change.
