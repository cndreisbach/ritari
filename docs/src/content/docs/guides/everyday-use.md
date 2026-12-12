---
title: Everyday use
description: Finding, editing, moving, archiving, and merging notes without breaking links.
---

The knowledge base is files, so the honest answer to "how do I fix this note" is
"open it in your editor". These commands exist for the changes where hand-editing
loses something: links to other notes, derived footnotes, generated listings, and
the change log.

## Finding things

```bash
rit search jwt                          # every term must match
rit search --type task --meta state=open
rit search token --category constraint   # notes with a [constraint] observation
rit search --relation depends_on
rit search --meta 'priority=high|urgent'
rit search --include-daily --include-archived jwt
```

Filter-only searches (no text) return newest first. `--limit` defaults to 20;
`0` or less means all.

```bash
rit ls decisions            # concept IDs under a directory
rit ls                      # every live concept ID
rit recent                  # what changed lately
rit context decisions/auth-uses-jwt --depth 2   # follow links outward
```

`context` is the traversal command: it starts at a note and walks relations and
links outward, which is how you see what else a decision touches before you
change it.

## Reading

```bash
rit note read "Auth uses JWT"           # parsed: frontmatter, observations, relations, trust
rit note view decisions/auth-uses-jwt   # raw markdown bytes
rit daily                               # today's note, created if missing
rit daily 2026-07-28                    # a previous day
rit brief                               # latest daily notes plus open tasks
```

`note read` tells you things the file does not: the derived trust tier, the
resolved links, and which sources cite which observation.

## Editing

`note write` merges: repeat a title and observations, relations, tags, and
sources are added. `note edit` sets: `--tags api` replaces the tag list with
`api`, and `--op …` rewrites the body.

Body operations:

| Operation | What it does |
| --- | --- |
| `append` / `prepend` | Add content at the end or start of the document |
| `find_replace` | Replace text, with `--count` to require a number of matches |
| `replace_section` | Replace everything under a `--section` heading |
| `insert_before_section` / `insert_after_section` | Insert around a heading |
| `replace_body` | Replace the document, keeping frontmatter, observations, relations |
| `replace_narrative` | Replace a daily note's prose, keeping `# Touched` and your sections |
| `remove_observation` | Remove one observation, named as you would write it for `--obs` |

Frontmatter edits are flags rather than operations: `--title`, `--description`,
`--tags`, `--resource`, `--meta key=value`, and `--source-id` with
`--source-resource` / `--source-title` to correct a source in place.

Two safety flags matter when an agent is editing: `--dry-run` shows the result
without writing, and `--expect-hash` (from `rit note read`) fails the write if
the file changed since it was read.

```bash
rit note edit tasks/ship-v2 --op replace_section --section Steps \
  --content="- [x] Build
- [ ] Write release notes"
```

## Moving, archiving, merging

Identity is the path, so moving a note is a real change: every link to it, every
relation target, every source footnote points at the old path.

```bash
rit note move decisions/auth-uses-jwt decisions/jwt-auth
```

`note move` is the only correct way to relocate a note; it rewrites the links
that pointed at the old path. Never rename the file by hand.

```bash
rit note archive tasks/ship-v2        # moves it to tasks/archive/ship-v2
rit note unarchive tasks/archive/ship-v2
```

Archiving retires a note without losing it. It stays addressable and linkable,
drops out of search by default, is exempt from hygiene warnings, and is listed
under its directory's archive section. It is deliberately not a `state` value: a
task can be `done` and still live, or archived with its state recording how it
ended.

```bash
rit note delete decisions/old-plan --redirect-to decisions/new-plan
rit note merge notes/jwt-notes decisions/auth-uses-jwt
```

`note delete` reports every link it breaks; `--redirect-to` repoints them
instead. `note merge` folds one note into another losslessly: observations keep
their own citations, duplicates union theirs, links and sources that named the
merged note follow it, and the merged note is deleted.

```bash
rit note verify decisions/auth-uses-jwt --by human:you@example.com
```

`verify` records an independent confirmation. Trust tiers are derived from those
entries, never stored: `unverified`, `human-reviewed`, or `machine-confirmed`.

## Projects and output

```bash
rit -p work search auth          # a specific bundle
RITARI_PROJECT=work rit brief    # the same, for a session
```

Output follows the caller: a terminal gets prose, anything else gets flat YAML.
Override with `-o text`, `-o yaml`, or `-o json` (newline-delimited flat
objects).

Next: [maintaining a knowledge base](../maintaining/), which is the part agents
are usually worse at than you are.
