---
title: With your agent
description: Install the skills and hooks that teach an agent to search before writing, brief itself at session start, and consolidate what it learned.
---

`rit` is usable by hand, but it is built for an agent to drive. Two pieces make
that work: **skills**, which are instructions the agent reads, and **hooks**,
which run `rit` before the agent's first turn.

## Skills

```bash
rit install skills                  # ~/.agents/skills
rit install skills --agent claude   # ~/.claude/skills
rit install skills --dir ./skills   # anywhere else
```

Three skills are installed:

- **`ritari`** — the core workflow: search before writing, one fact per
  observation, write for resumability, move with `note move`. It carries
  reference files the agent reads before writing notes, tasks, and daily notes,
  and before linting.
- **`ritari-ingest`** — turn an external document, transcript, or email into
  notes with provenance.
- **`ritari-dream`** — consolidate: promote durable facts out of daily notes,
  merge redundant notes, condense overgrown ones, archive what they replace.

The skills are part of the product, not an example: a change in how an agent
should drive the CLI ships with a matching change to the skill in the same
release.

Reinstall after every upgrade:

```bash
rit install skills --force --cleanup
```

`--force` overwrites skill files that differ from the installed version;
`--cleanup` removes named skills this version no longer ships. Without them,
`rit` keeps your local edits and tells you which files differ.

## Hooks: a session starts briefed

A hook runs `rit brief` when an agent session starts, so the agent begins with
the latest daily notes and every open task already in context:

```bash
cd ~/src/my-app
rit -p work install hooks --agent claude
rit -p work install hooks --agent claude --local   # settings.local.json
```

The hook is written into the project directory (the current one, or `--dir`),
never into your user-level agent settings, so it fires only for sessions in that
project. It runs `rit --project work --output text brief`, which means `rit`
must be on the `PATH` of the process that starts the agent.

Without a hook, the agent can still run `rit brief` itself; the skill tells it
to.

## On Pi

The Pi package registers typed tools instead of shelling out by hand, plus the
session-start brief:

```bash
pi install npm:pi-ritari
```

`pi-ritari` calls `rit` for every read and write, so there is no second
implementation of the bundle format and no direct file access from the agent.

## Output an agent can parse

`rit` decides by itself whether it is talking to a person or a program:

- In a terminal: readable text.
- Without a terminal (how agents run it): flat YAML, one document or a `---`
  stream with a header, no flag required.

`-o text`, `-o yaml`, and `-o json` force a format. JSON is newline-delimited
flat objects, the same documents as the YAML stream. Failures print
`success: false` with an `error` key and exit non-zero, so an agent can branch on
it without parsing prose.

## Who wrote this

Every write is stamped with an actor. `rit` recognizes Claude Code, Codex,
Cursor, Rovo Dev, and Pi from the environment; an agent that names its model is
stamped `<agent>/<model>`. Otherwise it uses the configured author or your git
email:

```bash
rit config author human:you@example.com
```

A bare address is stored as `human:you@example.com`, so a person is never
mistaken for an agent, and `RITARI_AGENT_MODEL` overrides the model an agent is
stamped with.

## What the workflow looks like

A well-behaved session is short:

1. **Start** with `rit brief` (or the hook) and `rit search` for whatever the
   task touches.
2. **During** work, write what was decided or learned, with a source. Keep one
   fact per observation. Keep the task note's state current if the work will
   outlast the session.
3. **Finish** with the day's narrative and open threads in `rit daily`, then
   `rit lint`.

The skills encode those three steps; the [maintaining
guide](../maintaining/) covers the periodic consolidation that keeps the bundle
worth searching.
