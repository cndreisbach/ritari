package survey

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cndreisbach/ritari/internal/bundle"
)

var now = time.Date(2026, 7, 29, 12, 0, 0, 0, time.UTC)

func open(t *testing.T, files map[string]string) *bundle.Bundle {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
	}
	b, err := bundle.Open(root)
	require.NoError(t, err)
	return b
}

func ids(f Finding) []string {
	var out []string
	for _, c := range f.Notes {
		out = append(out, c.ID)
	}
	return out
}

func run(t *testing.T, b *bundle.Bundle, o Options) []Finding {
	t.Helper()
	if o.MinSimilarity == 0 {
		o.MinSimilarity = DefaultMinSimilarity
	}
	if o.MaxObservations == 0 {
		o.MaxObservations = DefaultMaxObservations
	}
	if o.StaleDays == 0 {
		o.StaleDays = DefaultStaleDays
	}
	o.Now = now
	fs, err := Run(b, o)
	require.NoError(t, err)
	return fs
}

func TestTitleWords(t *testing.T) {
	assert.Equal(t, []string{"auth", "uses", "jwt"}, TitleWords("Auth uses JWT"))
	assert.Equal(t, []string{"notes", "routing"}, TitleWords("Notes on the routing of notes"))
}

func TestSimilar(t *testing.T) {
	b := open(t, map[string]string{
		"ideas/skill-routing.md":             "---\ntype: idea\ntitle: Skill routing\ntags: [skills]\n---\n\n[r](/ideas/skill-routing-notes.md)\n",
		"ideas/skill-routing-notes.md":       "---\ntype: idea\ntitle: Skill routing notes\ntags: [skills]\n---\n",
		"ideas/routing-for-skill.md":         "---\ntype: idea\ntitle: Routing for skill\n---\n",
		"decisions/skill-routing.md":         "---\ntype: decision\ntitle: Skill routing\ntags: [skills]\n---\n",
		"ideas/unrelated.md":                 "---\ntype: idea\ntitle: Unrelated thing\ntags: [skills]\n---\n",
		"ideas/archive/skill-routing-old.md": "---\ntype: idea\ntitle: Skill routing old\narchived: true\n---\n",
	})
	fs := run(t, b, Options{Kinds: []string{Similar}})
	require.Len(t, fs, 1, "a decision never pairs with an idea, archived notes are left out, and a lone shared tag is not enough")
	f := fs[0]
	assert.Equal(t, []string{"ideas/routing-for-skill", "ideas/skill-routing", "ideas/skill-routing-notes"}, ids(f), "pairs over the threshold join one cluster")
	assert.Equal(t, 75, f.Similarity, "the strongest pair, Skill routing and its notes: title words 4, tag 1, and the mutual link 1, of 8")
	assert.Equal(t, []string{"title words: routing, skill", "tags: skills", "link to each other"}, f.Shared)

	assert.Empty(t, run(t, b, Options{Kinds: []string{Similar}, MinSimilarity: 90}))
	assert.Len(t, run(t, b, Options{Kinds: []string{Similar}, Type: "decision"}), 0)
}

func TestCommonFeaturesDoNotCount(t *testing.T) {
	files := map[string]string{
		"projects/roadmap.md": "---\ntype: project\ntitle: Roadmap\n---\n",
	}
	for _, n := range []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot"} {
		files["ideas/"+n+".md"] = "---\ntype: idea\ntitle: " + n + " plan\ntags: [roadmap]\n---\n\n- part_of [Roadmap](/projects/roadmap.md)\n"
	}
	fs := run(t, open(t, files), Options{Kinds: []string{Similar}})
	assert.Empty(t, fs, "a tag, title word, and link target on six notes says nothing about any two of them")
}

func TestOvergrownFinishedStale(t *testing.T) {
	var obs strings.Builder
	for i := 0; i < 16; i++ {
		obs.WriteString("- [fact] f" + string(rune('a'+i)) + "\n")
	}
	b := open(t, map[string]string{
		"notes/big.md":        "---\ntype: note\ntitle: Big\n---\n\n# Observations\n" + obs.String(),
		"notes/small.md":      "---\ntype: note\ntitle: Small\n---\n\n# Observations\n- [fact] one\n",
		"tasks/done.md":       "---\ntype: task\ntitle: Done task\nstate: done\ngenerated: {by: x, at: 2026-07-01T00:00:00Z}\n---\n",
		"ideas/no.md":         "---\ntype: idea\ntitle: Rejected idea\nstate: Rejected\ngenerated: {by: x, at: 2026-06-01T00:00:00Z}\n---\n",
		"tasks/open.md":       "---\ntype: task\ntitle: Open task\nstate: open\n---\n",
		"tasks/archive/x.md":  "---\ntype: task\ntitle: Archived\nstate: done\narchived: true\n---\n",
		"notes/old.md":        "---\ntype: note\ntitle: Old\ngenerated: {by: x, at: 2026-05-01T00:00:00Z}\n---\n\n# Observations\n- [open-thread] a\n- [Open-Thread] b\n",
		"notes/recent.md":     "---\ntype: note\ntitle: Recent\ngenerated: {by: x, at: 2026-07-20T00:00:00Z}\n---\n\n# Observations\n- [open-thread] a\n",
		"daily/2026-05-01.md": "---\ntype: daily\ntitle: \"2026-05-01\"\ngenerated: {by: x, at: 2026-05-01T00:00:00Z}\n---\n\n# Observations\n- [open-thread] a\n",
	})
	fs := run(t, b, Options{Kinds: []string{Overgrown, Finished, Stale}})
	require.Len(t, fs, 4)
	assert.Equal(t, Overgrown, fs[0].Kind)
	assert.Equal(t, []string{"notes/big"}, ids(fs[0]))
	assert.Equal(t, 16, fs[0].Observations)
	assert.Equal(t, Finished, fs[1].Kind)
	assert.Equal(t, []string{"ideas/no"}, ids(fs[1]), "oldest first")
	assert.Equal(t, "Rejected", fs[1].State)
	assert.Equal(t, []string{"tasks/done"}, ids(fs[2]))
	assert.Equal(t, Stale, fs[3].Kind)
	assert.Equal(t, []string{"notes/old"}, ids(fs[3]), "recent threads and daily notes are left out")
	assert.Equal(t, 2, fs[3].OpenThreads)
	assert.Equal(t, "2026-05-01", fs[3].Changed)

	assert.Len(t, run(t, b, Options{Kinds: []string{Finished}, Limit: 1}), 1)
	assert.Len(t, run(t, b, Options{Kinds: []string{Stale}, StaleDays: 5}), 2)
}

func TestUnknownKind(t *testing.T) {
	_, err := Run(open(t, nil), Options{Kinds: []string{"bogus"}})
	assert.EqualError(t, err, `unknown kind "bogus" (known: similar, overgrown, finished, stale)`)
}
