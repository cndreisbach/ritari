---
title: Concepts and file format
description: What a bundle, a concept, and the frontmatter fields are, and the conventions the tool reads in the body.
---

Ritari stores a knowledge base in the [Open Knowledge Format (OKF)
v0.2](https://github.com/GoogleCloudPlatform/open-knowledge-format/blob/main/SPEC.md).
The full contract is [SPECIFICATION.md](https://github.com/cndreisbach/ritari/blob/main/SPECIFICATION.md);
this page is the working summary.

## Bundle, concept, ID

- A **bundle** is a directory tree of markdown files plus reserved files.
- A **concept** (a note) is one `.md` file with frontmatter, anywhere in the
  tree, except the reserved names `index.md` and `log.md`.
- A **concept ID** is the bundle-relative path without `.md`, always with
  forward slashes: `decisions/auth-uses-jwt`. Identity is the path — no UUID, no
  permalink column.

Nested directories are read. The tool only *creates* notes at
`<type-directory>/<slug>.md`.

```
work/
  index.md              generated
  log.md                generated
  ritari.yaml           optional: this bundle's types
  sources/              optional raw material, never concepts
  decisions/
    index.md            generated
    auth-uses-jwt.md
    archive/            archived notes from this directory
      index.md          generated
  daily/
    2026-07-29.md
```

## Frontmatter

| Key | Type | Notes |
| --- | --- | --- |
| `type` | string | Required. Decides the directory. |
| `title` | string | Falls back to the last path segment of the ID. |
| `description` | string | One sentence; this is what listings show. |
| `resource` | string | URI of what the note is *about*, not where a fact came from. |
| `tags` | list | Topic. Free to change; `type` is not. |
| `sources` | list of `{id, resource, title}` | Provenance. |
| `generated` | `{by, at}` | Who last changed the content, and when. |
| `verified` | list of `{by, at}` | Independent confirmations. |
| `archived` | boolean | `true` retires the note. |
| `status` | string | OKF lifecycle: `draft`, `stable`, `deprecated`. Not workflow state. |
| `state` | string | Workflow state by convention (`open`, `done`, `active`, `accepted`). |
| anything else | any YAML | Preserved verbatim across rewrites. |

Unknown keys survive every rewrite. A recognized field with the wrong shape is
ignored and reported by lint as `malformed-field`. Frontmatter that is not valid
YAML makes the file unparseable, and only that: the note is skipped, never
fatal to the bundle.

Use `state` for workflow, never `status`: OKF reserves `status` for lifecycle,
and `search --meta state=open` is how open tasks are found.

## Body

Everything above the first heading is **narrative** — free prose. The tool's own
sections are top-level headings; matching is case-insensitive and ignores heading
level, so a hand-written `## Observations` still counts.

### Observations

One fact per line, inside a section headed `Observations`:

```markdown
# Observations
- [decision] Use JWT for stateless auth #security [^1]
- [constraint] Tokens expire after 15m (per security audit) [^1]
```

- The bracketed **category** is open-ended: `decision`, `constraint`,
  `next-step`, `open-thread`, `outcome`, `context`, and so on. Reuse categories
  so they stay searchable (`rit search --category constraint`).
- `#tags` in the line become tags and are stripped from the content, except
  numbers (`#42`) and hex colors (`#ff00aa`).
- A trailing `(parenthesized group)` becomes the observation's context.
- `[^n]` references attribute the line to a source.
- A bullet in any other section is ordinary markdown, not a fact, so a whole
  plan can live in a note without its checkboxes becoming observations.

### Relations

A list item that is only a relation type and a link:

```markdown
# Relations
- depends_on [User Database Schema](/references/user-database-schema.md)
```

With no leading token the relation type is `links_to`. Relation types are
open-ended (`depends_on`, `part_of`, `implements`, `decided_by`, `supersedes`…)
and searchable with `rit search --relation depends_on`. A relation repeated with
a new type is a second edge, not a replacement.

### Sources and footnotes

`sources` lives in frontmatter. The `[^n]:` definitions at the end of the body
are derived from it on every write; never maintain them by hand. Writing a fact
with `--source` adds the entry and attaches the citation to the line that
carries it, including when that line already existed.

## Types and directories

A note's type decides its directory, so type is the most stable property a note
has; topic belongs in tags.

| Type | Directory | Summary |
| --- | --- | --- |
| `decision` | `decisions` | A choice made, with its rationale. |
| `note` | `notes` | General knowledge (the default). |
| `task` | `tasks` | Work in progress, with state. |
| `person` | `people` | A human and what you know about them. |
| `project` | `projects` | An ongoing effort. |
| `meeting` | `meetings` | A meeting and what came out of it. |
| `reference` | `references` | A pointer to an external resource. |
| `preference` | `preferences` | How the user wants things done. |
| `daily` | `daily` | A day's narrative. |

A new note's file name is the slug of its title: lowercase, runs of anything
outside `[a-z0-9]` collapsed to `-`, trimmed. An undeclared type is not an error;
its directory is the pluralized type name, and lint warns.

Declare your own vocabulary in `ritari.yaml` at the bundle root:

```yaml
types:
  - name: incident
    dir: incidents
    summary: An outage and its timeline.
```

A non-empty list **replaces** the defaults; `note` and `daily` are always
present. The file travels with the bundle, so a cloned knowledge base keeps its
types.

## Daily notes

`daily/YYYY-MM-DD.md` is the authored record of a day: prose narrative, plus
whatever observations (open threads, loose facts) and sections you add.
`rit daily` appends a paragraph at the end of the narrative and leaves your own
sections alone. `# Touched` is generated from the day's change log, so never
write it by hand; `rit daily --refresh` re-derives it.

Daily notes are excluded from search unless you pass `--include-daily`, which is
why a fact that will still matter next month belongs on a typed note.

## Identity, links, traversal

Links are ordinary markdown links to bundle-relative paths, and they are what
`rit context` follows. Because identity is the path, renaming a file breaks
every link to it, which is why `rit note move` exists and rewrites them.

## Trust

`note verify --by human:you@example.com` appends a confirmation. Tiers are
derived, never stored: `unverified`, `human-reviewed` (any entry whose `by`
starts with `human:`), or `machine-confirmed` (entries, none human). They are
advisory, and filterable with `rit search --meta trust=human-reviewed`.

## Conformance

A bundle Ritari writes satisfies OKF v0.2 and passes `okflint validate` without
errors. Any OKF-aware tool can read it. `rit lint` reports conformance errors
and Ritari's own warnings; see [maintaining a knowledge
base](../../guides/maintaining/).
