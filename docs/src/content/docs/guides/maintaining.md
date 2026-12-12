---
title: Maintaining a knowledge base
description: Lint, regenerate listings, survey what needs consolidating, and keep the bundle worth searching as it grows.
---

A memory that only grows stops being a memory. Ritari's answer is to keep the
health checks cheap enough that an agent can run them, and the consolidations
explicit enough that a human approves them.

## Lint

```bash
rit lint
rit lint --conformance        # errors only
rit lint --strict             # warnings fail too
rit lint --rule dangling-link --rule orphan
rit lint --categories decision,constraint,next-step
```

Lint never writes. Findings are **errors** (OKF's hard requirements: a bundle
with any is non-conformant) or **warnings** (Ritari's opinions). Only errors fail
the command, because OKF forbids rejecting a bundle over a missing optional
field.

| Rule | Severity | Fires when |
| --- | --- | --- |
| `unparseable` | error | The frontmatter cannot be parsed |
| `missing-type` | error | `type` is absent or blank |
| `unknown-type` | warning | `type` is not in the vocabulary |
| `missing-title`, `missing-description` | warning | The note appears bare in listings |
| `type-directory-mismatch` | warning | The note is not in the directory its type implies (the message includes the exact `note move`) |
| `duplicate-title` | warning | Two notes share a title |
| `dangling-link` | warning | A link points at a note or file that does not exist |
| `stale-index` | warning | A generated listing is out of date |
| `orphan` | warning | No links in, no links out, not daily, not archived |
| `stale-verification` | warning | The note changed after it was last verified |
| `malformed-field` | warning | A recognized field has the wrong shape and is ignored |
| `hidden-content`, `hidden-instruction` | warning | Text a reader of the rendered note cannot see, or hidden text that reads like an instruction to a model |
| `archive-location` | warning | The archived flag and the directory disagree |

Two of these deserve a sentence each. `hidden-content` exists because
an agent reads raw markdown while you read the rendered page: HTML comments,
invisible characters, and mixed-script words can say something different to each
of you. `hidden-instruction` flags hidden text that looks like a prompt
injection. Archived notes are exempt from the hygiene warnings but still get the
conformance and safety checks.

## Regenerate listings

```bash
rit index --check    # fail if any index.md is stale, without writing
rit index            # rewrite them
```

`index.md` files are generated on every write, so this only matters after a hand
edit. `log.md` is the change history, also generated.

## Survey, then consolidate

`rit survey` reads the whole bundle and lists four kinds of candidate:

```bash
rit survey
rit survey --kind similar --type decision
rit survey --min-similarity 60 --max-observations 20
```

- **similar** — clusters of same-type notes that look like one topic (weighted
  Jaccard over shared features, joined at `--min-similarity`, default 50).
- **overgrown** — notes with at least `--max-observations` observations
  (default 15).
- **finished** — notes whose `state` is `done` or `rejected` and that are still
  live.
- **stale** — notes with an `open-thread` observation untouched for more than
  `--stale-days` days (default 30).

Survey only reports. The consolidation it points at is a set of ordinary edits:

- Similar notes: `rit note merge from into`, which keeps every observation,
  unions citations, repoints links and sources, and deletes the merged note.
- Overgrown notes: condense with `rit note edit --op replace_section`, carrying
  provenance by hand as you go.
- Finished and stale notes: resolve or archive with `rit note archive`; the note
  stays linkable and drops out of search.

If you use an agent, the `ritari-dream` skill is exactly this loop: a light pass
that promotes durable facts out of recent daily notes, and a deep pass built on
`survey`, `merge`, section condensing, and archive, with your approval before
anything is rewritten.

## Keep it in git

There is nothing special to back up. `git init` in the bundle, commit after a
working session, and the agent's memory becomes reviewable history — every
added observation, every archived note, every move. A remote is optional; the
tool never syncs anything itself.

Two behaviors make concurrent use safe: writes take a lock, and every write is
atomic, so an interrupted command leaves either the old file or the new one.
Writes are also refused when the file changed since it was read, if you passed
`--expect-hash`.

## Repair the odd file

A note that fails to parse is skipped by every command and reported by
`unparseable`. Fix the frontmatter in your editor and the note is back; nothing
else in the bundle was affected. If a listing looks wrong, `rit index --check`
names the stale file.

## Upgrade without surprises

After `brew upgrade ritari` (or `go install …@latest`), run
`rit install skills --force --cleanup` if you use the skills, then `rit lint`.
New warnings usually name their own fix; the tool's opinions are warnings
precisely so an upgrade cannot reject a bundle that was valid yesterday.
