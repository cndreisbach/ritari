package note

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustParse(t *testing.T, s string) *Note {
	t.Helper()
	n, err := Parse([]byte(s))
	require.NoError(t, err)
	return n
}

func TestAbsorb(t *testing.T) {
	into := mustParse(t, `---
type: idea
title: Routing
tags: [skills]
sources:
  - id: "1"
    resource: Session A
---

Keep three skills.

# Observations
- [idea] Collapse skills [^1]
- [open-thread] Rerun skill-usage [^1]

# Relations
- part_of [Roadmap](/projects/roadmap.md)

[^1]: Session A
`)
	from := mustParse(t, `---
type: idea
title: Routing notes
description: Notes on routing.
resource: https://example.com/routing
tags: [routing, skills]
sources:
  - id: "1"
    resource: Session B
  - id: "2"
    resource: Session A
priority: low
---

Measured in a session [^1].

# Observations
- [open-thread] Rerun skill-usage [^2]
- [context] Descriptions decide routing [^1]

# Relations
- part_of [Roadmap](/projects/roadmap.md)
- relates_to [Routing](/ideas/routing.md)
- uses [Pi](/references/pi.md)

[^1]: Session B
[^2]: Session A
`)
	res := into.Absorb(from, "Routing notes", "ideas/routing")
	assert.Equal(t, AbsorbResult{AddedObs: 1, AddedRels: 1, AddedSources: 1, SkippedKeys: []string{"priority"}}, res)
	assert.Equal(t, []string{"skills", "routing"}, into.FM.Tags)
	assert.Equal(t, "Notes on routing.", into.FM.Description, "a blank description is filled in")
	assert.Equal(t, "https://example.com/routing", into.FM.Resource)
	assert.Equal(t, `---
type: idea
title: Routing
description: Notes on routing.
resource: https://example.com/routing
tags: [skills, routing]
sources:
  - id: "1"
    resource: Session A
  - id: "2"
    resource: Session B
---

Keep three skills.

# Routing notes

Measured in a session [^2].

# Observations
- [idea] Collapse skills [^1]
- [open-thread] Rerun skill-usage [^1]
- [context] Descriptions decide routing [^2]

# Relations
- part_of [Roadmap](/projects/roadmap.md)
- uses [Pi](/references/pi.md)

[^1]: Session A
[^2]: Session B
`, string(Render(into)))
}

func TestAbsorbIntoEmptyNote(t *testing.T) {
	into := mustParse(t, "---\ntype: note\ntitle: Target\n---\n")
	from := mustParse(t, "---\ntype: note\ntitle: Observations\n---\n\nSome prose.\n")
	res := into.Absorb(from, "Observations", "notes/target")
	assert.Equal(t, AbsorbResult{}, res)
	assert.Equal(t, "# From Observations\n\nSome prose.\n", into.Body, "a heading that would open an Observations section is renamed")
}

func TestDropRelationsTo(t *testing.T) {
	body := "Prose links [old](/notes/old.md).\n\n# Relations\n- relates_to [Old](/notes/old.md)\n- uses [Other](/notes/other.md)\n"
	got, n := DropRelationsTo(body, "notes/self", "notes/old")
	assert.Equal(t, 1, n)
	assert.Equal(t, "Prose links [old](/notes/old.md).\n\n# Relations\n- uses [Other](/notes/other.md)\n", got, "prose links are not relations")

	got, n = DropRelationsTo("Text.\n\n# Relations\n- relates_to [Old](old.md)\n", "notes/self", "notes/old")
	assert.Equal(t, 1, n)
	assert.Equal(t, "Text.\n", got, "an emptied Relations section goes, and relative links resolve")

	got, n = DropRelationsTo(body, "notes/self", "notes/none")
	assert.Equal(t, 0, n)
	assert.Equal(t, body, got)
}

func TestDedupeRelations(t *testing.T) {
	body := "- [x](/a.md)\n- [x](/a.md)\n\n# Relations\n- uses [A](/a.md)\n- uses [B](/b.md)\n  - uses [A](/a.md)\n"
	got, n := DedupeRelations(body)
	assert.Equal(t, 1, n)
	assert.Equal(t, "- [x](/a.md)\n- [x](/a.md)\n\n# Relations\n- uses [A](/a.md)\n- uses [B](/b.md)\n", got, "only the Relations section is deduplicated")
}
