package bundle

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mergeSeed has a note to merge away, a target, and notes that link to each.
func mergeSeed(t *testing.T) string {
	t.Helper()
	return writeFiles(t, map[string]string{
		"ideas/routing.md":       "---\ntype: idea\ntitle: Routing\nsources:\n  - id: \"1\"\n    resource: Session A\n---\n\n# Observations\n- [idea] Collapse skills [^1]\n\n# Relations\n- relates_to [Routing notes](/ideas/routing-notes.md)\n\n[^1]: Session A\n",
		"ideas/routing-notes.md": "---\ntype: idea\ntitle: Routing notes\nsources:\n  - id: \"1\"\n    resource: Session B\n---\n\nSee [the decision](../decisions/skills.md) [^1].\n\n# Observations\n- [context] Descriptions decide routing [^1]\n\n# Relations\n- relates_to [Routing](/ideas/routing.md)\n\n[^1]: Session B\n",
		"decisions/skills.md":    "---\ntype: decision\ntitle: Skills\nsources:\n  - id: \"1\"\n    resource: /ideas/routing-notes.md\n---\n\n# Observations\n- [decision] Three skills [^1]\n\n# Relations\n- affects [Routing notes](/ideas/routing-notes.md)\n- affects [Routing](/ideas/routing.md)\n\n[^1]: [/ideas/routing-notes.md](/ideas/routing-notes.md)\n",
	})
}

func TestMerge(t *testing.T) {
	root := mergeSeed(t)
	res, err := Merge(root, testEnv(), "Routing notes", "ideas/routing", false)
	require.NoError(t, err)
	assert.Equal(t, MergeResult{Status: "merged", From: "ideas/routing-notes", Into: "ideas/routing", Path: filepath.Join(root, "ideas", "routing.md"),
		AddedObs: 1, AddedRels: 0, AddedSources: 1, RewroteLinksIn: []string{"decisions/skills"}}, res)
	_, err = os.Stat(filepath.Join(root, "ideas", "routing-notes.md"))
	assert.True(t, os.IsNotExist(err), "the merged note is deleted")
	assert.Equal(t, `---
type: idea
title: Routing
sources:
  - id: "1"
    resource: Session A
  - id: "2"
    resource: Session B
generated: {by: human:jane@acme.com, at: 2026-07-29T12:00:00Z}
---

# Routing notes

See [the decision](/decisions/skills.md) [^2].

# Observations
- [idea] Collapse skills [^1]
- [context] Descriptions decide routing [^2]

[^1]: Session A
[^2]: Session B
`, readFile(t, root, "ideas/routing.md"), "relations between the two notes are dropped, and the prose's links and citations follow it")
	assert.Equal(t, `---
type: decision
title: Skills
sources:
  - id: "1"
    resource: /ideas/routing.md
---

# Observations
- [decision] Three skills [^1]

# Relations
- affects [Routing](/ideas/routing.md)

[^1]: [/ideas/routing.md](/ideas/routing.md)
`, readFile(t, root, "decisions/skills.md"), "links and sources follow, take the new title, and collapse when they repeat")
	assert.Contains(t, readFile(t, root, "log.md"), "* **Merge**: ideas/routing-notes (into ideas/routing)\n* **Update**: [Routing](/ideas/routing.md)\n")
	assert.NotContains(t, readFile(t, root, "ideas/index.md"), "Routing notes")
}

func TestMergeDryRun(t *testing.T) {
	root := mergeSeed(t)
	before := readFile(t, root, "ideas/routing.md")
	res, err := Merge(root, testEnv(), "ideas/routing-notes", "ideas/routing", true)
	require.NoError(t, err)
	assert.Equal(t, "dry-run", res.Status)
	assert.Contains(t, res.Rendered, "- [context] Descriptions decide routing [^2]")
	assert.Equal(t, []string{"decisions/skills"}, res.RewroteLinksIn)
	assert.Equal(t, before, readFile(t, root, "ideas/routing.md"))
	_, err = os.Stat(filepath.Join(root, "ideas", "routing-notes.md"))
	assert.NoError(t, err)
	_, err = os.Stat(filepath.Join(root, "log.md"))
	assert.True(t, os.IsNotExist(err), "a dry run records nothing")
}

func TestMergeRefusals(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"notes/a.md":            "---\ntype: note\ntitle: A\n---\n",
		"notes/archive/b.md":    "---\ntype: note\ntitle: B\narchived: true\n---\n",
		"daily/2026-07-28.md":   "---\ntype: daily\ntitle: \"2026-07-28\"\n---\n",
		"notes/archive/c.md":    "---\ntype: note\ntitle: C\narchived: true\n---\n",
		"notes/with-meta.md":    "---\ntype: note\ntitle: With meta\nstate: open\n---\n\n# Observations\n- [a] b\n",
		"notes/without-meta.md": "---\ntype: note\ntitle: Without meta\n---\n",
	})
	_, err := Merge(root, testEnv(), "notes/a", "A", false)
	assert.EqualError(t, err, "cannot merge notes/a into itself")
	_, err = Merge(root, testEnv(), "daily/2026-07-28", "notes/a", false)
	assert.EqualError(t, err, "daily notes cannot be merged; promote what matters to a typed note instead")
	_, err = Merge(root, testEnv(), "notes/a", "notes/archive/b", false)
	assert.EqualError(t, err, "notes/archive/b is archived; restore it (rit note unarchive notes/archive/b) before merging a live note into it")
	_, err = Merge(root, testEnv(), "notes/archive/c", "notes/archive/b", false)
	assert.NoError(t, err, "archived into archived is fine")
	res, err := Merge(root, testEnv(), "notes/with-meta", "notes/without-meta", false)
	require.NoError(t, err)
	assert.Equal(t, "notes/without-meta keeps its own frontmatter; not carried over from notes/with-meta: state", res.Warning)
}

func TestDeleteRedirect(t *testing.T) {
	root := mergeSeed(t)
	_, err := Delete(root, testEnv(), "ideas/routing-notes", "ideas/routing-notes")
	assert.EqualError(t, err, "cannot redirect ideas/routing-notes to itself")
	res, err := Delete(root, testEnv(), "ideas/routing-notes", "Routing")
	require.NoError(t, err)
	assert.Equal(t, "ideas/routing", res.RedirectedTo)
	assert.Equal(t, []string{"decisions/skills", "ideas/routing"}, res.RedirectedLinksIn)
	assert.Equal(t, []string{}, res.BrokeLinksIn)
	assert.NotContains(t, readFile(t, root, "ideas/routing.md"), "# Relations", "the target loses its relation to the deleted note")
	assert.Contains(t, readFile(t, root, "decisions/skills.md"), "resource: /ideas/routing.md\n")
	assert.Contains(t, readFile(t, root, "log.md"), "* **Delete**: ideas/routing-notes (redirected to ideas/routing)\n")
}

func TestTouchedNamesMergedNotes(t *testing.T) {
	root := mergeSeed(t)
	env := testEnv()
	for _, title := range []string{"Scratch", "Draft"} {
		_, err := Write(root, env, WriteOpts{Title: title, Obs: []string{"a: b"}})
		require.NoError(t, err)
	}
	_, err := Merge(root, env, "notes/scratch", "notes/draft", false)
	require.NoError(t, err)
	_, err = Daily(root, env, DailyOpts{Notes: []string{"Day one"}})
	require.NoError(t, err)
	daily := readFile(t, root, "daily/2026-07-29.md")
	assert.Contains(t, daily, "- notes/scratch — merged into [Draft](/notes/draft.md)\n")
}
