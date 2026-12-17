---
type: task
title: Build the Ritari website
description: "A public docs site for Ritari: what it is, why, install, everyday use, maintenance, and reference, built with Astro Starlight in docs/."
sources:
  - id: "1"
    resource: Clinton, development session 2026-12-12
  - id: "2"
    resource: https://github.com/cndreisbach/ritari/pull/31
    title: PR 31
  - id: "3"
    resource: https://github.com/cndreisbach/ritari/pull/32
    title: PR 32
generated: {by: human:cndreisbach, at: 2026-12-12T19:57:51Z}
priority: high
state: done
---

# Observations
- [context] docs/ is canonical for prose; README.md shrinks to a pitch plus links; SPECIFICATION.md stays at the repo root as the contract and the site links to it
- [decision] Astro Starlight for the generator, because a custom landing page and theme can make it distinctive and Node is already pinned for pi-ritari
- [context] Homebrew and go install are the two install paths; rit install skills and hooks are how an agent gets the workflow
- [idea] Generate the CLI reference from the kong command tree so flags cannot drift
- [outcome] docs/ scaffolds Astro 7 + Starlight 0.43 with a custom Hero, warm ink palette, serif headings, and a rune mark; landing plus seven pages and the generated command reference build clean under mise run docs:build [^1]
- [outcome] cmd/rit-docs and internal/clidoc render the kong tree to markdown, with tests; mise tasks docs:cli, docs:install, docs:dev, docs:build, docs:preview; CI checks the generated page and builds the site; docs.yml deploys to Pages [^1]
- [outcome] README trimmed to a pitch, install, quick start, and links; AGENTS.md records docs/ as canonical and the docs tasks; all Go tests, vet, gofmt, and golangci-lint are clean [^1]
- [outcome] Review fixes: pronunciation on the landing and on why-ritari with the scribe etymology, all in-content links corrected to resolve against the page URL, and docs/scripts/check-links.mjs failing the build on broken internal links [^1]
- [outcome] Committed on feat/website in three commits (clidoc generator, the site, the KB) and opened PR 31 https://github.com/cndreisbach/ritari/pull/31 [^2]
- [state] done [^2] [^3]
- [outcome] PR 31 merged and v6.1.0 released; the site is live at https://cndreisbach.github.io/ritari/ [^2] [^3]
- [outcome] The first deploy failed because Pages was not enabled on the repository; enabled it with build_type=workflow, and the rerun deployed cleanly [^2] [^3]
- [outcome] PR 32 moves configure-pages, upload-pages-artifact, and deploy-pages to current majors, which stop the Node 20 deprecation warnings [^2] [^3]

# Relations
- implements [Ritari website](/ideas/ritari-website.md)
- part_of [Roadmap](/projects/roadmap.md)

[^1]: Clinton, development session 2026-12-12
[^2]: [PR 31](https://github.com/cndreisbach/ritari/pull/31)
[^3]: [PR 32](https://github.com/cndreisbach/ritari/pull/32)
