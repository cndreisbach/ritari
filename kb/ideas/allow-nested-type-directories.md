---
type: idea
title: Allow nested type directories
description: type-directory-mismatch should accept a note in a subdirectory of its type's directory, as OKF bundles nest them.
sources:
  - id: "1"
    resource: Upstream OKF bundle test, development session 2026-10-18 (cloud)
  - id: "2"
    resource: Clinton, development session 2026-12-01
generated: {by: claude-code, at: 2026-12-01T17:14:22Z}
priority: medium
state: proposed
---

# Observations
- [context] Google's ga4 and crypto_bitcoin bundles keep Reference notes in references/metrics/ and references/joins/; rit flags all 12 as type-directory-mismatch and suggests flattening them [^1]
- [idea] Treat <type-dir>/<any subpath> as matching; rit still creates notes at <type-dir>/<slug>.md [^1]
- [context] Archive into a subdirectory is a special case: <type-dir>/archive/ holds that type's archived notes [^2]

# Relations
- part_of [Roadmap](/projects/roadmap.md)
- relates_to [Test against the upstream OKF example bundles](/tasks/archive/test-against-the-upstream-okf-example-bundles.md)
- relates_to [Archive into a subdirectory](/ideas/archive/archive-into-a-subdirectory.md)

[^1]: Upstream OKF bundle test, development session 2026-10-18 (cloud)
[^2]: Clinton, development session 2026-12-01
