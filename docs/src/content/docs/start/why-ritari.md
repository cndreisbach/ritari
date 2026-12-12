---
title: Why Ritari
description: Why a knowledge base of plain markdown files beats a database, a vector store, or vendor memory for an agent that has to remember across sessions.
---

An AI agent starts every conversation knowing nothing. Everything it worked out
last time, every decision it recorded, every preference you stated, is gone. The
usual answers are to paste more history into the prompt, to let a vendor keep
the memory on your behalf, or to store embeddings in a vector database. Each one
trades away something: context window, control, or the guarantee that what the
agent remembers is still true.

Ritari takes a fourth road: **the memory is a directory of files**.

## The problem is not retrieval

Retrieval is solved. The hard parts are trust and upkeep:

- Can you **see** what the agent knows, and correct it?
- Can you tell **which agent** wrote that, and **when**?
- Will a year of writes leave a pile nobody can search, or a graph you can walk?
- What happens when the tool that stored it changes owners, formats, or prices?

A knowledge base you cannot open in your editor fails all four. So does one that
only grows: memory needs consolidation the way code needs deletion.

## Why files

Ritari's design follows from one rule: **files are the only state**.

- **Nothing can drift.** Directory listings, the link graph, and search results
  are computed from the files on every command. There is no index to rebuild and
  no cache to invalidate. Delete every derived file and the next command makes
  it again.
- **Identity is the path.** A note's ID is its bundle-relative path without the
  `.md`: `decisions/auth-uses-jwt`. No UUIDs, no permalinks, no database rows.
  Renaming a file is a real change, and the tool's `note move` rewrites every
  link to it.
- **Writes are additive and convergent.** Writing the same fact twice does not
  duplicate it. A repeat that arrives with a new source adds that citation to
  the line that already exists.
- **One bad file costs one file.** A note that fails to parse is skipped by
  every command and reported by `rit lint`. It never locks you out of the
  knowledge base.
- **Your tools already work.** Diff a note, blame a paragraph, commit a session,
  review an agent's memory in a pull request. `grep` works. So does every editor,
  sync tool, and backup you already trust.
- **It never phones home.** `rit` has no network client at all. Fetching a
  document is the agent's job; `rit` records the fact and a pointer back to the
  source.

## What it is not

- **Not a vector store.** Search is lexical and structured: words, types, tags,
  observation categories, relations, and any frontmatter field. You can predict
  why a result matched; nothing is hidden in an embedding.
- **Not a chat log.** Notes are facts, decisions, tasks, people, preferences,
  meetings. A session's transcript is not memory; the three conclusions worth
  keeping are.
- **Not a service.** No account, no sync server, no quota. The registry that
  maps names to directories lives in your home directory; the notes live
  wherever you point it.
- **Not a schema you fight.** Types decide directories, and a type outside the
  vocabulary is not an error. Declare your own in `ritari.yaml` when the defaults
  do not fit.

## What an agent gets from it

The tool alone is a good CLI. The **skills** shipped inside it are what make an
agent use it well: search before writing, write one observation per fact, keep a
daily note for session continuity, keep a task note for work that will be
resumed, ingest documents with provenance, and consolidate the knowledge base
periodically so it stays worth searching.

That is the whole pitch. A memory the agent maintains, that you can read, that
gets better as it is consolidated, and that outlives whichever assistant wrote
it.

## The name

Ritari is Icelandic. *Rita* is to write; *-ari* is the one who does it, so a
ritari is one who writes, a scribe. Say it like Italy: **rit-ari**. The mark in
the corner is the r-rune, raido.

Next: [install it](../install/), or skip to [five minutes with
`rit`](../quick-start/).
