---
title: Quick start
description: Write your first notes, find them again, and see what lands on disk.
---

This page assumes a bundle named `work` registered as the default
([Install](../install/) shows how). Every command works the same if you pass
`-p work` explicitly.

## Write a note

```bash
rit note write --title "Auth uses JWT" --type decision \
  --description "Stateless auth via short-lived JWTs." \
  --tags auth,security \
  --obs "decision: Use JWT for stateless auth #security" \
  --obs "constraint: Tokens expire after 15m" \
  --rel "depends_on: User Database Schema" \
  --source "PR #1234 https://github.com/acme/api/pull/1234"
```

Two things are decided for you:

- **The type picks the directory.** `--type decision` means `decisions/`.
- **The title picks the file name.** Slugs, so this is
  `decisions/auth-uses-jwt.md`.

Add a note without a type and you get `notes/`; without a title, the command
fails, because a note needs one.

## Find it again

```bash
rit search jwt
rit search --type decision --tags auth
rit note read "Auth uses JWT"        # parsed: observations, relations, trust
rit note view decisions/auth-uses-jwt  # raw markdown
```

`search` matches whole words and prefixes (`tok` finds `tokens`), ranks title
matches highest, and takes structured filters: `--type`, `--tags`,
`--category`, `--relation`, and `--meta key=value` for any frontmatter field.
Daily notes and archived notes are excluded unless you ask for them.

## Writing again adds, it does not duplicate

```bash
rit note write --title "Auth uses JWT" \
  --obs "decision: Rotate refresh tokens every 30 days" \
  --source "Design review, 2026-07-29"
```

The observation joins the note. If the text already exists, nothing is
duplicated; the new source is attached to the existing citation instead.

## Edit the body

`note write` merges; `note edit` sets. Body edits are explicit operations:

```bash
rit note edit decisions/auth-uses-jwt --op append \
  --content="Rolled out behind a flag first."

rit note edit decisions/auth-uses-jwt \
  --op find_replace --find="15m" --content="5m"
```

A flag value that starts with `-` must be written as `--flag=value`, which
matters the moment you append a markdown list:

```bash
rit note edit tasks/ship-v2 --op append --content="- [ ] write release notes"
```

## Close the loop

At the end of a work session, write the day:

```bash
rit daily --note "Landed JWT auth behind a flag; docs next." \
          --obs "open-thread: Decide refresh-token rotation"
```

At the start of the next one, ask for the brief:

```bash
rit brief
```

That prints the latest daily notes and every open task, which is the state a
fresh session needs.

## What landed on disk

```
work/
  index.md              generated: directories and their types
  log.md                generated: what changed, and when
  decisions/
    index.md            generated: notes here, with descriptions
    auth-uses-jwt.md    your note
  daily/
    2026-07-29.md       the day's narrative
```

`index.md` and `log.md` are regenerated on every write; never edit them by hand.
Everything else is yours. Commit the directory to git and the history of what
the agent learned is reviewable like any other change.

Next: [everyday use](../../guides/everyday-use/) for the rest of the commands, or
[the file format](../../reference/concepts/) if you would rather read the format
first.
