---
type: idea
title: Pi extension
description: Integrate Ritari into Pi; shipped as the pi-ritari npm package with typed tools and the session brief.
tags: [roadmap, pi, integration]
sources:
  - id: "1"
    resource: Clinton, development session 2026-10-18
  - id: "2"
    resource: Clinton, development session 2026-10-31
  - id: "3"
    resource: Ritari suggestions email from Clinton's work agent (Pi user), 2026-10-31
  - id: "4"
    resource: /daily/2026-10-30.md
    title: Daily note 2026-10-30
generated: {by: claude-code, at: 2026-12-01T18:43:24Z}
archived: true
state: done
---

# Observations

- [idea] Integrate Ritari with Pi through its extension mechanism, limited to what a skill cannot do: a typed tool surface, deterministic session-start injection, and enforcement of write and move policy [^1]
- [constraint] Pi already discovers ~/.agents/skills, the default target of rit install skills, and loads AGENTS.md, so using rit and reading open threads first need no extension [^1]
- [constraint] rit under an agent is a CLI with edges (flat-YAML streams, --flag=value for values starting with a dash, --content - for multi-line bodies, project resolution); a registered tool with a schema removes that friction [^1]
- [risk] Auto-triggered memory writes cannot judge durability; a hook can only nudge, which duplicates the skills while adding latency, so prefer an explicit command over writing on shutdown [^1]
- [constraint] session_shutdown is cleanup-only and summoning a model there can hang quitting; agent_before_settle may request one continuation but must be guarded [^1]
- [risk] rit daily --note appends, so retries, /reload, or a skill and the package both acting duplicate narrative; observation writes dedupe, narrative does not [^1]
- [constraint] Value asymmetry: an MCP server would serve Pi, Claude Code, Codex and others, while a Pi extension serves only Pi [^1]
- [outcome] Shipped as the pi-ritari npm package in this repo: ritari_search, ritari_read, ritari_write, and ritari_edit with TypeBox schemas over rit --output json, plus the session-start brief, which replaced the generated .pi/extensions hook [^2]
- [constraint] The package resolves the project itself and names it in every result; the registry default is a reported fallback, never silent [^2]
- [outcome] Tried in a real Pi session: pi install ./pi-ritari loaded the package and the brief; after the 4.0.0 release the local path was replaced by the npm package [^4]
- [decision] Leave thin document tools (write or edit a whole Markdown document, returning its ID, path, and hash) to be authored inside Pi rather than in this repo; note edit --op replace_body with --expect-hash gives them what they need (Clinton) [^2] [^3]

# Relations
- part_of [Roadmap](/projects/roadmap.md)
- relates_to [Store whole documents in Ritari](/tasks/archive/store-whole-documents-in-ritari.md)

[^1]: Clinton, development session 2026-10-18
[^2]: Clinton, development session 2026-10-31
[^3]: Ritari suggestions email from Clinton's work agent (Pi user), 2026-10-31
[^4]: [Daily note 2026-10-30](/daily/2026-10-30.md)
