---
type: idea
title: Ritari website
description: A public site that explains what Ritari is, why an agent wants it, and how to install, use, and maintain a knowledge base.
tags: [docs, website]
sources:
  - id: "1"
    resource: Clinton, development session 2026-12-12
generated: {by: human:cndreisbach, at: 2026-12-12T19:57:51Z}
priority: medium
state: done
---

# Observations
- [idea] A site for prospective users: what Ritari is, why an agent needs long-term memory, install, everyday use, and maintaining a knowledge base
- [context] Today the only prose is README.md (209 lines) and SPECIFICATION.md (2253 lines, the contract); there is no docs directory and no site
- [idea] Generate the CLI reference from rit --help rather than write it by hand, in keeping with regenerate-don't-hand-maintain
- [idea] Render the agent skills as a for-agents section, since the skills are part of the product
- [outcome] Site implemented on feat/website with Astro Starlight: splash landing with a custom hero, a warm palette, seven documentation pages, a generated command reference, and a Pages workflow [^1]
- [decision] Resolved: docs/ is canonical, Astro Starlight is the generator (customised for a unique look), the CLI reference is generated, and the spec stays at the repo root and is linked [^1]
- [state] done
- [outcome] Shipped in v6.1.0; the site is live at https://cndreisbach.github.io/ritari/
- [open-thread] Decide whether the site gets a custom domain; docs/astro.config.mjs site and base are the only changes

# Relations
- part_of [Roadmap](/projects/roadmap.md)
- decided_by [Website built with Astro Starlight](/decisions/website-built-with-astro-starlight.md)

[^1]: Clinton, development session 2026-12-12
