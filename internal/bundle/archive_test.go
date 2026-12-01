package bundle

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArchiveMovesIntoArchiveDir(t *testing.T) {
	root := seed(t)
	_, err := SetArchived(root, testEnv(), "projects/login-flow", false)
	assert.EqualError(t, err, "projects/login-flow is not archived")

	res, err := SetArchived(root, testEnv(), "projects/login-flow", true)
	require.NoError(t, err)
	assert.Equal(t, "archived", res.Status)
	assert.Equal(t, "projects/archive/login-flow", res.ID)
	assert.Equal(t, "projects/login-flow", res.From)
	assert.Equal(t, filepath.Join(root, "projects", "archive", "login-flow.md"), res.Path)
	assert.Equal(t, []string{}, res.RewroteLinksIn)
	_, err = os.Stat(filepath.Join(root, "projects", "login-flow.md"))
	assert.True(t, os.IsNotExist(err))
	moved := readFile(t, root, "projects/archive/login-flow.md")
	assert.Contains(t, moved, "archived: true\n")
	assert.Contains(t, moved, "(/decisions/auth-uses-jwt.md#why)", "its own relative links become absolute")

	assert.Equal(t, "# Projects\n\n# Archived\n\n* [Archived Projects](/projects/archive/index.md) - 1 note\n", readFile(t, root, "projects/index.md"),
		"a directory whose notes are all archived keeps an index that links its archive")
	assert.Equal(t, "# Archived Projects\n\n* [Login flow](/projects/archive/login-flow.md)\n", readFile(t, root, "projects/archive/index.md"))
	rootIndex := readFile(t, root, "index.md")
	assert.Contains(t, rootIndex, "* [Projects](/projects/index.md)")
	assert.NotContains(t, rootIndex, "projects/archive")

	_, err = SetArchived(root, testEnv(), "projects/login-flow", true)
	assert.EqualError(t, err, "projects/archive/login-flow is already archived", "the old ID falls back to the archive")

	res, err = SetArchived(root, testEnv(), "Login flow", false)
	require.NoError(t, err)
	assert.Equal(t, "restored", res.Status)
	assert.Equal(t, "projects/login-flow", res.ID)
	assert.Equal(t, "projects/archive/login-flow", res.From)
	assert.NotContains(t, readFile(t, root, "projects/login-flow.md"), "archived")
	_, err = os.Stat(filepath.Join(root, "projects", "archive", "index.md"))
	assert.True(t, os.IsNotExist(err), "an emptied archive's index is removed")
	assert.Contains(t, readFile(t, root, "log.md"),
		"* **Archive**: [Login flow](/projects/archive/login-flow.md) (was projects/login-flow)\n"+
			"* **Restore**: [Login flow](/projects/login-flow.md) (was projects/archive/login-flow)\n")
}

func TestArchiveRewritesInboundLinks(t *testing.T) {
	root := seed(t)
	res, err := SetArchived(root, testEnv(), "decisions/auth-uses-jwt", true)
	require.NoError(t, err)
	assert.Equal(t, []string{"projects/login-flow"}, res.RewroteLinksIn)
	login := readFile(t, root, "projects/login-flow.md")
	assert.Contains(t, login, "(/decisions/archive/auth-uses-jwt.md#why)")
	assert.Contains(t, login, "- uses [Auth uses JWT](/decisions/archive/auth-uses-jwt.md)")
	assert.Contains(t, readFile(t, root, "decisions/index.md"), "# Decisions\n\n# Archived\n\n* [Archived Decisions](/decisions/archive/index.md) - 1 note\n")
}

func TestArchiveCollision(t *testing.T) {
	root := seed(t)
	_, err := SetArchived(root, testEnv(), "projects/login-flow", true)
	require.NoError(t, err)
	_, err = Write(root, testEnv(), WriteOpts{Title: "Login flow", Type: "project", Obs: []string{"a: b"}})
	require.NoError(t, err)
	_, err = SetArchived(root, testEnv(), "projects/login-flow", true)
	assert.EqualError(t, err, "cannot archive projects/login-flow: projects/archive/login-flow already exists; move one of them first (rit note move)")
	_, err = SetArchived(root, testEnv(), "projects/archive/login-flow", false)
	assert.EqualError(t, err, "cannot restore projects/archive/login-flow: projects/login-flow already exists; move one of them first (rit note move)")
	assert.NotContains(t, readFile(t, root, "projects/login-flow.md"), "archived", "a refused archive changes nothing")
	assert.Contains(t, readFile(t, root, "projects/archive/login-flow.md"), "archived: true\n", "a refused restore changes nothing")
}

func TestArchiveInPlace(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"daily/2026-07-28.md":    "---\ntype: daily\ntitle: \"2026-07-28\"\n---\n\nA day.\n",
		"notes/archive/stray.md": "---\ntype: note\ntitle: Stray\n---\n",
		"loose.md":               "---\ntype: note\ntitle: Loose\n---\n",
	})
	res, err := SetArchived(root, testEnv(), "daily/2026-07-28", true)
	require.NoError(t, err)
	assert.Equal(t, "daily/2026-07-28", res.ID, "daily notes archive in place")
	res, err = SetArchived(root, testEnv(), "notes/archive/stray", true)
	require.NoError(t, err)
	assert.Equal(t, "notes/archive/stray", res.ID, "a note already in an archive directory stays there")

	res, err = SetArchived(root, testEnv(), "loose", true)
	require.NoError(t, err)
	assert.Equal(t, "archive/loose", res.ID, "a loose note goes to the root's archive")
	rootIndex := readFile(t, root, "index.md")
	assert.Contains(t, rootIndex, "# Archived\n\n* [Archived](/archive/index.md) - 1 note\n")
	assert.NotContains(t, rootIndex, "](/archive/index.md) (")
	assert.Equal(t, "# Archived\n\n* [Loose](/archive/loose.md)\n", readFile(t, root, "archive/index.md"))
	assert.Equal(t, "# Notes\n\n# Archived\n\n* [Archived Notes](/notes/archive/index.md) - 1 note\n", readFile(t, root, "notes/index.md"))
}

func TestResolvePrefersLiveNotesAndFallsBackToArchive(t *testing.T) {
	b := openFiles(t, map[string]string{
		"ideas/archive/foo.md": "---\ntype: idea\ntitle: Foo\narchived: true\n---\n",
		"ideas/foo.md":         "---\ntype: idea\ntitle: Foo\n---\n",
		"ideas/archive/bar.md": "---\ntype: idea\ntitle: Bar\narchived: true\n---\n",
	})
	c, err := b.Resolve("Foo")
	require.NoError(t, err)
	assert.Equal(t, "ideas/foo", c.ID, "a live note wins a title match")
	c, err = b.Resolve("Bar")
	require.NoError(t, err)
	assert.Equal(t, "ideas/archive/bar", c.ID, "an archived note still matches when no live one does")
	for _, ref := range []string{"ideas/bar", "/ideas/bar.md", "ideas/bar.md", filepath.Join(b.Root, "ideas", "bar.md")} {
		c, err = b.Resolve(ref)
		require.NoError(t, err, ref)
		assert.Equal(t, "ideas/archive/bar", c.ID, ref)
	}
	_, err = b.Resolve("ideas/baz")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestWriteSkipsArchivedNotes(t *testing.T) {
	root := seed(t)
	_, err := SetArchived(root, testEnv(), "decisions/auth-uses-jwt", true)
	require.NoError(t, err)
	res, err := Write(root, testEnv(), WriteOpts{Title: "Auth uses JWT", Type: "decision", Obs: []string{"decision: Rotate keys monthly"}})
	require.NoError(t, err)
	assert.Equal(t, "created", res.Status, "a new note takes the retired title")
	assert.Equal(t, "decisions/auth-uses-jwt", res.ID)
	assert.NotContains(t, readFile(t, root, "decisions/archive/auth-uses-jwt.md"), "Rotate keys")

	_, err = Write(root, testEnv(), WriteOpts{Title: "Login flow", Type: "note", Rels: []string{"uses: decisions/archive/auth-uses-jwt"}})
	require.NoError(t, err)
	assert.Contains(t, readFile(t, root, "projects/login-flow.md"), "- uses [Auth uses JWT](/decisions/archive/auth-uses-jwt.md)", "an explicit archived ID still links")
}

func TestWriteRefusesNoteArchivedInPlace(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"decisions/old.md": "---\ntype: decision\ntitle: Old\narchived: true\n---\n",
	})
	_, err := Write(root, testEnv(), WriteOpts{Title: "Old", Type: "decision", Obs: []string{"a: b"}})
	assert.EqualError(t, err, "note decisions/old is archived; restore it to add to it (rit note unarchive decisions/old), or move it into decisions/archive/ to write a new note with this title (rit note move decisions/old decisions/archive/old)")
	assert.NotContains(t, readFile(t, root, "decisions/old.md"), "a: b")
}

func TestRelationTargetFallsBackToArchive(t *testing.T) {
	root := seed(t)
	_, err := SetArchived(root, testEnv(), "decisions/auth-uses-jwt", true)
	require.NoError(t, err)
	_, err = Write(root, testEnv(), WriteOpts{Title: "Signup flow", Type: "project", Rels: []string{"uses: decisions/auth-uses-jwt"}})
	require.NoError(t, err)
	assert.Contains(t, readFile(t, root, "projects/signup-flow.md"), "- uses [Auth uses JWT](/decisions/archive/auth-uses-jwt.md)")
}
