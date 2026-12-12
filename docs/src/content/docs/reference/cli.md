---
title: Command reference
description: Every rit command and flag, generated from the command tree.
---

This page is generated from the `rit` command tree by `mise run docs:cli`.
Do not edit it by hand: change the command tree and regenerate.

## Global flags

These apply to every command.

| Flag | Description |
| --- | --- |
| `-h, --help` | Show context-sensitive help. |
| `-o, --output=text\|yaml\|json` | Output format (default: yaml unless stdout is a terminal). |
| `-p, --project=NAME` | Project to operate on (default: RITARI_PROJECT, then the registry default). |

## `rit note`

Write, read, edit, and manage notes.

```text
rit note <command>
```

### `rit note write`

Create a note, or add to an existing one.

```text
rit note write --title=STRING [flags]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--title=STRING` | Note title (also its file name). (required) |
| `--type="note"` | Note type; decides its directory. |
| `--description=STRING` | One-sentence summary. |
| `--tags=STRING` | Comma-separated tags (merged with existing). |
| `--resource=STRING` | Canonical URI of what the note is about. |
| `--meta=KEY=VALUE` | Extra frontmatter field (repeatable). |
| `--content=STRING` | Body markdown, or - for stdin (new notes; to revise an existing body use note edit --op replace_body). |
| `--obs=CATEGORY: TEXT` | Observation to add (repeatable). |
| `--rel=TYPE: TARGET` | Relation to add (repeatable). |
| `--source=SOURCE` | Source for this write's observations (repeatable). |
| `--force` | Replace an existing note instead of adding to it. |
| `--dry-run` | Show the result without writing. |
| `--allow-empty` | Allow a note with no body. |
| `--expect-hash=STRING` | Fail unless the existing note's file still has this hash (from note read). |

### `rit note read`

Show a parsed view of a note.

```text
rit note read <ref>
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<ref>` | Note ID, path, or title. |

### `rit note view`

Print a note's raw markdown.

```text
rit note view <ref> [flags]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<ref>` | Note ID, path, or title. |

**Flags**

| Flag | Description |
| --- | --- |
| `--body` | Print only the document: no frontmatter, Observations, Relations, or source footnotes. |

### `rit note edit`

Edit a note's body and/or set frontmatter fields.

```text
rit note edit <ref> [flags]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<ref>` | Note ID, path, or title. |

**Flags**

| Flag | Description |
| --- | --- |
| `--op=""` | Body operation: append, prepend, find_replace, replace_section, insert_before_section, insert_after_section, replace_body (replace the document, keeping metadata, observations, and relations), replace_narrative (replace a daily note's narrative, keeping its sections), remove_observation (remove the observation --find names, written as for --obs). |
| `--content=STRING` | Content for the operation, or - for stdin. |
| `--section=STRING` | Section heading for section operations. |
| `--find=STRING` | Text to find (find_replace), or the observation to remove, as for --obs (remove_observation). |
| `--count=INT` | Expected number of occurrences (find_replace) or matching observations (remove_observation). |
| `--title=TITLE` | Set the title (does not move the file). |
| `--description=DESCRIPTION` | Set the description. |
| `--tags=TAGS` | Replace the tags (comma-separated). |
| `--resource=RESOURCE` | Set the resource URI. |
| `--meta=KEY=VALUE` | Set an extra frontmatter field (repeatable). |
| `--source-id=STRING` | The numbered source that --source-resource and --source-title update. |
| `--source-resource=SOURCE-RESOURCE` | Set that source's resource; text with spaces is shown without a link. |
| `--source-title=SOURCE-TITLE` | Set that source's title; empty clears it. |
| `--expect-hash=STRING` | Fail unless the note's file still has this hash (from note read). |
| `--dry-run` | Show the result without writing. |

### `rit note verify`

Record an independent confirmation of a note.

```text
rit note verify <ref> [flags]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<ref>` | Note ID, path, or title. |

**Flags**

| Flag | Description |
| --- | --- |
| `--by=STRING` | Verifier (default: the detected actor). |

### `rit note move`

Relocate a note, rewriting links to it.

```text
rit note move <ref> <dest>
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<ref>` | Note ID, path, or title. |
| `<dest>` | Destination path relative to the bundle root. |

### `rit note archive`

Retire a note into its directory's archive/ (keeps it linkable).

```text
rit note archive <ref>
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<ref>` | Note ID, path, or title. |

### `rit note unarchive`

Restore an archived note out of archive/.

```text
rit note unarchive <ref>
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<ref>` | Note ID, path, or title. |

### `rit note delete`

Remove a note, reporting broken links (or redirecting them).

```text
rit note delete <ref> [flags]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<ref>` | Note ID, path, or title. |

**Flags**

| Flag | Description |
| --- | --- |
| `--redirect-to=STRING` | Point links and sources that name the note at this note instead. |

### `rit note merge`

Fold one note into another, redirect links to it, and delete it.

```text
rit note merge <from> <into> [flags]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<from>` | The note to fold in and delete (ID, path, or title). |
| `<into>` | The note that receives it (ID, path, or title). |

**Flags**

| Flag | Description |
| --- | --- |
| `--dry-run` | Show the merged note without writing. |

## `rit read`

Print a note's raw markdown.

```text
rit read <ref> [flags]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<ref>` | Note ID, path, or title. |

**Flags**

| Flag | Description |
| --- | --- |
| `--body` | Print only the document: no frontmatter, Observations, Relations, or source footnotes. |

## `rit search`

Search notes by text and structured filters.

```text
rit search [<query>] [flags]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `[<query>]` | Search terms (all must match). |

**Flags**

| Flag | Description |
| --- | --- |
| `--type=STRING` | Only notes of this type. |
| `--category=STRING` | Only notes with an observation in this category. |
| `--tags=STRING` | Only notes with all of these tags (comma-separated). |
| `--relation=STRING` | Only notes with a relation of this type. |
| `--meta=KEY=VALUE` | Frontmatter filter; a\|b for alternatives (repeatable). |
| `--include-daily` | Include daily notes. |
| `--include-archived` | Include archived notes. |
| `--limit=20` | Maximum results; 0 or less for all. |

## `rit context`

Follow links outward from a note.

```text
rit context <ref> [flags]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<ref>` | Starting note. |

**Flags**

| Flag | Description |
| --- | --- |
| `--depth=1` | How many links to follow. |

## `rit daily`

Open or write a day's note.

```text
rit daily [<date>] [flags]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `[<date>]` | YYYY-MM-DD (default: today). |

**Flags**

| Flag | Description |
| --- | --- |
| `--note=PARAGRAPH` | Narrative paragraph, or - for stdin (repeatable). |
| `--description=STRING` | Set the day's description. |
| `--obs=CATEGORY: TEXT` | Observation to add (repeatable). |
| `--rel=TYPE: TARGET` | Relation to add (repeatable). |
| `--source=SOURCE` | Source for this write's observations (repeatable). |
| `--refresh` | Only re-derive the # Touched section; never creates the note. |

## `rit brief`

Print the latest daily notes and open tasks, for the start of a session.

```text
rit brief [flags]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--days=2` | How many of the latest daily notes to include. |

## `rit recent`

List recently modified notes.

```text
rit recent [flags]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--limit=20` | Maximum notes; 0 or less for all. |

## `rit ls`

List concept IDs.

```text
rit ls [<dir>]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `[<dir>]` | Only IDs under this directory. |

## `rit index`

Regenerate or check index.md files.

```text
rit index [flags]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--check` | Report stale index files without writing. |

## `rit lint`

Report conformance errors and hygiene warnings.

```text
rit lint [flags]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--conformance` | Report errors only. |
| `--rule=RULE` | Only this rule (repeatable). |
| `--strict` | Fail on warnings too. |
| `--categories=STRING` | Allowed observation categories (comma-separated). |

## `rit survey`

List candidates for consolidation: similar, overgrown, finished, and stale notes.

```text
rit survey [flags]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--kind=KIND,...` | Only this kind of finding: similar, overgrown, finished, or stale (repeatable). |
| `--type=STRING` | Only notes of this type. |
| `--min-similarity=50` | Percent similarity at which two notes count as similar. |
| `--max-observations=15` | Observation count at which a note counts as overgrown. |
| `--stale-days=30` | Days without a change after which a note's open threads count as stale. |
| `--limit=10` | Maximum findings of each kind; 0 or less for all. |

## `rit types`

List the type vocabulary.

```text
rit types [flags]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--yaml` | Print the vocabulary as ritari.yaml content. |

## `rit project`

Manage the project registry.

```text
rit project <command>
```

### `rit project list`

List registered projects.

```text
rit project list
```

### `rit project init`

Create a new bundle and register it.

```text
rit project init <name> <path> [flags]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<name>` | Project name. |
| `<path>` | Directory for the new bundle. |

**Flags**

| Flag | Description |
| --- | --- |
| `--default` | Make it the default project. |

### `rit project add`

Register an existing bundle.

```text
rit project add <name> <path> [flags]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<name>` | Project name. |
| `<path>` | Existing bundle directory. |

**Flags**

| Flag | Description |
| --- | --- |
| `--default` | Make it the default project. |

### `rit project remove`

Unregister a project (files are untouched).

```text
rit project remove <name>
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<name>` | Project name. |

### `rit project default`

Set the default project.

```text
rit project default <name>
```

**Arguments**

| Argument | Description |
| --- | --- |
| `<name>` | Project name. |

## `rit config`

Get or set configuration.

```text
rit config <command>
```

### `rit config author`

Get or set the configured author identity (human:<id>).

```text
rit config author [<value>]
```

**Arguments**

| Argument | Description |
| --- | --- |
| `[<value>]` | New author, conventionally human:<id>. |

## `rit install`

Install agent integrations.

```text
rit install <command>
```

### `rit install skills`

Install the agent skills.

```text
rit install skills [flags]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--agent=STRING` | Target agent: agents (~/.agents/skills) or claude (~/.claude/skills). |
| `--dir=STRING` | Install into this directory instead. |
| `--force` | Overwrite installed skill files that differ from this version. |
| `--cleanup` | Remove installed ritari-* skills this version no longer ships. |

### `rit install hooks`

Install session-start hooks into a project.

```text
rit install hooks --agent=claude,... [flags]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--agent=claude,...` | Agent to install for: claude (repeatable, or comma-separated). (required) |
| `--dir=STRING` | Project directory to install into (default: the current directory). |
| `--local` | Claude Code: write .claude/settings.local.json instead of settings.json. |

## `rit version`

Print the version.

```text
rit version
```

