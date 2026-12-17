---
type: decision
title: Website built with Astro Starlight
description: The public site is an Astro Starlight project in docs/, with a custom theme, a generated command reference, and GitHub Pages deployment.
tags: [docs, website, astro]
sources:
  - id: "1"
    resource: Clinton, development session 2026-12-12
  - id: "2"
    resource: https://coolors.co/e63946-736f4e-fbfff1-998fc7-1d3557
    title: Palette
generated: {by: human:cndreisbach, at: 2026-12-12T21:54:53Z}
state: accepted
---

# Observations
- [decision] Use Astro Starlight rather than MkDocs or Hugo; Clinton wanted a unique site, so the default Starlight look is overridden with a custom Hero component, warm ink-on-parchment palette, serif headings, and a rune mark [^1]
- [decision] docs/ is canonical for user documentation; README.md shrinks to a pitch, install, a quick start, and links, and SPECIFICATION.md stays at the repo root as the contract with the site linking to it [^1]
- [decision] Generate the command reference from the kong command tree (cmd/rit-docs, internal/clidoc) instead of writing flags by hand, and fail CI when the committed page differs from a fresh generation [^1]
- [decision] Deploy to GitHub Pages from .github/workflows/docs.yml on pushes to main that touch docs/, the command tree, or linked prose; site and base live in docs/astro.config.mjs, so a custom domain changes two lines [^1]
- [constraint] Astro 7 and Starlight 0.43 need Node, which mise already pins for pi-ritari; the site builds with mise run docs:build [^1]
- [context] The site has ten pages: a splash landing, why-ritari, install, quick-start, everyday-use, with-your-agent, maintaining, concepts, the generated command reference, and the 404 [^1]
- [constraint] Markdown links resolve against the page's own URL, so a page at start/install/ reaches its sibling as ../quick-start/ and a cross-tree target as ../../guides/x; npm run build fails on a link that resolves to nothing (docs/scripts/check-links.mjs) [^1]
- [fact] Starlight 0.43 does not run astro.config's markdown.rehypePlugins on docs pages, and Astro 7 moved its default processor to Sätteri, so link rewriting needs a script rather than a rehype plugin [^1]
- [outcome] Clinton's review picked the rune mark and asked for a pronunciation guide; the landing says pronounced like Italy: rit-ari, and why-ritari explains the name (Icelandic rita, to write, plus -ari: a scribe) and the r-rune [^1]
- [decision] Recolor the site with Clinton's Iceland palette (red e63946, moss 736f4e, snow fbfff1, lilac 998fc7, navy 1d3557): snow and navy by day, a navy fjord under a lilac sky by night; the rune mark has light and dark variants and the favicon follows prefers-color-scheme [^1] [^2]
- [constraint] Solid buttons use d62839 rather than e63946 so white labels clear WCAG AA (4.9:1); every text pair in both themes measures at least 4.5:1 [^1] [^2]
- [fact] Custom Expressive Code themes under Astro 7 + Starlight 0.43 emit a stylesheet the pages do not link to (pages reference the default-theme hash), so code blocks keep Starlight's defaults until that is fixed upstream [^1] [^2]

# Relations
- relates_to [Ritari website](/ideas/ritari-website.md)

[^1]: Clinton, development session 2026-12-12
[^2]: [Palette](https://coolors.co/e63946-736f4e-fbfff1-998fc7-1d3557)
