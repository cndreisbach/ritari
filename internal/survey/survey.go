// Package survey maps where a knowledge base needs consolidating (§9.24): notes
// that look like the same topic, notes that have grown long, finished notes
// still in search, and open threads nobody has touched in a while. It only
// reads, and it only finds candidates; deciding what to do is the agent's job.
package survey

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/cndreisbach/ritari/internal/bundle"
	"github.com/cndreisbach/ritari/internal/note"
	"github.com/cndreisbach/ritari/internal/vocab"
)

// Finding kinds, in report order.
const (
	Similar   = "similar"
	Overgrown = "overgrown"
	Finished  = "finished"
	Stale     = "stale"
)

// Kinds lists every kind in report order.
var Kinds = []string{Similar, Overgrown, Finished, Stale}

// Defaults for Options.
const (
	DefaultMinSimilarity   = 50
	DefaultMaxObservations = 15
	DefaultStaleDays       = 30
	DefaultLimit           = 10
)

// FinishedStates are the `state` values that mark a note as finished.
var FinishedStates = []string{"done", "rejected"}

// Options select and tune a survey.
type Options struct {
	Kinds           []string // empty for all
	Type            string   // only notes of this type
	MinSimilarity   int      // percent
	MaxObservations int
	StaleDays       int
	Limit           int // per kind; non-positive for all
	Now             time.Time
}

// Finding is one candidate.
type Finding struct {
	Kind  string
	Notes []*bundle.Concept // one, or several for Similar
	// Similarity is the strongest pair's, in percent (Similar).
	Similarity int
	// Shared describes what the notes have in common (Similar).
	Shared       []string
	Observations int    // Overgrown
	State        string // Finished
	OpenThreads  int    // Stale
	Changed      string // Stale: the date of generated.at
}

// Run surveys the live, non-daily notes of b.
func Run(b *bundle.Bundle, o Options) ([]Finding, error) {
	for _, k := range o.Kinds {
		if !slices.Contains(Kinds, k) {
			return nil, fmt.Errorf("unknown kind %q (known: %s)", k, strings.Join(Kinds, ", "))
		}
	}
	var notes []*bundle.Concept
	for _, c := range b.Concepts {
		if c.IsDaily() || c.Note.FM.Archived {
			continue
		}
		if o.Type != "" && !strings.EqualFold(strings.TrimSpace(c.Note.FM.Type), strings.TrimSpace(o.Type)) {
			continue
		}
		notes = append(notes, c)
	}
	want := func(k string) bool { return len(o.Kinds) == 0 || slices.Contains(o.Kinds, k) }
	var out []Finding
	if want(Similar) {
		out = append(out, limit(similar(b, notes, o.MinSimilarity), o.Limit)...)
	}
	if want(Overgrown) {
		out = append(out, limit(overgrown(notes, o.MaxObservations), o.Limit)...)
	}
	if want(Finished) {
		out = append(out, limit(finished(notes), o.Limit)...)
	}
	if want(Stale) {
		out = append(out, limit(stale(notes, o.Now, o.StaleDays), o.Limit)...)
	}
	return out, nil
}

func limit(fs []Finding, n int) []Finding {
	if n > 0 && len(fs) > n {
		return fs[:n]
	}
	return fs
}

// stopWords are title words too common to say two notes share a topic.
var stopWords = map[string]bool{
	"a": true, "an": true, "and": true, "are": true, "as": true, "at": true, "be": true, "by": true,
	"for": true, "from": true, "in": true, "into": true, "is": true, "it": true, "its": true, "of": true,
	"on": true, "or": true, "the": true, "to": true, "with": true, "without": true,
}

// TitleWords are the words of a title that count toward similarity: its slug's
// words, minus stop words.
func TitleWords(title string) []string {
	var out []string
	for _, w := range strings.Split(vocab.Slug(title), "-") {
		if w != "" && !stopWords[w] && !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

// feature kinds and their weights in the similarity.
const (
	featTitle = "title"
	featTag   = "tag"
	featLink  = "link"
)

var weight = map[string]float64{featTitle: 2, featTag: 1, featLink: 1}

type feature struct{ kind, value string }

// similar finds groups of same-type notes whose titles, tags, and links overlap.
func similar(b *bundle.Bundle, notes []*bundle.Concept, minPct int) []Finding {
	g := b.Graph()
	all := map[string][]feature{}
	for _, c := range notes {
		var fs []feature
		for _, w := range TitleWords(c.Title()) {
			fs = append(fs, feature{featTitle, w})
		}
		for _, t := range c.Note.FM.Tags {
			if t = strings.ToLower(strings.TrimSpace(t)); t != "" && !slices.Contains(fs, feature{featTag, t}) {
				fs = append(fs, feature{featTag, t})
			}
		}
		for _, t := range outbound(b, g, c) {
			fs = append(fs, feature{featLink, t})
		}
		all[c.ID] = fs
	}
	// A feature many notes share (a roadmap tag, a project hub, a word in
	// every task title) says little about any two of them, so it does not count.
	common := max(5, len(notes)/10)
	count := map[feature]int{}
	for _, fs := range all {
		for _, f := range fs {
			count[f]++
		}
	}
	feats := map[string][]feature{}
	for id, fs := range all {
		for _, f := range fs {
			if count[f] <= common {
				feats[id] = append(feats[id], f)
			}
		}
	}

	// Candidate pairs share at least one feature and a type.
	byFeature := map[feature][]*bundle.Concept{}
	for _, c := range notes {
		for _, f := range feats[c.ID] {
			byFeature[f] = append(byFeature[f], c)
		}
	}
	type pair struct{ a, b *bundle.Concept }
	seen := map[[2]string]bool{}
	var pairs []pair
	for _, cs := range byFeature {
		for i := range cs {
			for j := i + 1; j < len(cs); j++ {
				a, c := cs[i], cs[j]
				if a.ID > c.ID {
					a, c = c, a
				}
				key := [2]string{a.ID, c.ID}
				if seen[key] || !strings.EqualFold(strings.TrimSpace(a.Note.FM.Type), strings.TrimSpace(c.Note.FM.Type)) {
					continue
				}
				seen[key] = true
				pairs = append(pairs, pair{a, c})
			}
		}
	}

	// Score pairs; those over the threshold join clusters.
	parent := map[string]string{}
	var find func(string) string
	find = func(id string) string {
		if p, ok := parent[id]; ok && p != id {
			parent[id] = find(p)
			return parent[id]
		}
		return id
	}
	type scored struct {
		pair
		pct    int
		shared []feature
		linked bool
	}
	var hits []scored
	for _, p := range pairs {
		linked := slices.Contains(g.Out[p.a.ID], p.b.ID) || slices.Contains(g.Out[p.b.ID], p.a.ID)
		pct, shared := jaccard(without(feats[p.a.ID], p.b.ID), without(feats[p.b.ID], p.a.ID), linked)
		if pct < minPct {
			continue
		}
		hits = append(hits, scored{p, pct, shared, linked})
		ra, rb := find(p.a.ID), find(p.b.ID)
		if ra != rb {
			if ra > rb {
				ra, rb = rb, ra
			}
			parent[rb] = ra
		}
	}

	byRoot := map[string]*Finding{}
	var roots []string
	byID := map[string]*bundle.Concept{}
	for _, c := range notes {
		byID[c.ID] = c
	}
	type sharedSet struct {
		feats  []feature
		linked bool
	}
	sharedBy := map[string]*sharedSet{}
	for _, h := range hits {
		r := find(h.a.ID)
		f := byRoot[r]
		if f == nil {
			f = &Finding{Kind: Similar}
			byRoot[r] = f
			roots = append(roots, r)
			sharedBy[r] = &sharedSet{}
		}
		for _, c := range []*bundle.Concept{h.a, h.b} {
			if !slices.Contains(f.Notes, c) {
				f.Notes = append(f.Notes, c)
			}
		}
		f.Similarity = max(f.Similarity, h.pct)
		for _, sf := range h.shared {
			if !slices.Contains(sharedBy[r].feats, sf) {
				sharedBy[r].feats = append(sharedBy[r].feats, sf)
			}
		}
		sharedBy[r].linked = sharedBy[r].linked || h.linked
	}
	var out []Finding
	for _, r := range roots {
		f := byRoot[r]
		sort.Slice(f.Notes, func(i, j int) bool { return f.Notes[i].ID < f.Notes[j].ID })
		f.Shared = describe(sharedBy[r].feats, sharedBy[r].linked)
		out = append(out, *f)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Similarity != out[j].Similarity {
			return out[i].Similarity > out[j].Similarity
		}
		if len(out[i].Notes) != len(out[j].Notes) {
			return len(out[i].Notes) > len(out[j].Notes)
		}
		return out[i].Notes[0].ID < out[j].Notes[0].ID
	})
	return out
}

// outbound lists c's distinct link targets, other than itself and daily notes.
func outbound(b *bundle.Bundle, g *bundle.Graph, c *bundle.Concept) []string {
	var out []string
	for _, t := range g.Out[c.ID] {
		if d, ok := b.Get(t); t == c.ID || (ok && d.IsDaily()) || slices.Contains(out, t) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// without drops the link to id from fs: two notes that link to each other
// count that once, as being linked.
func without(fs []feature, id string) []feature {
	return slices.DeleteFunc(slices.Clone(fs), func(f feature) bool { return f == feature{featLink, id} })
}

// jaccard is the weighted Jaccard similarity of two feature sets, in percent.
// Two notes that link to each other share one more feature of weight 1.
func jaccard(a, b []feature, linked bool) (int, []feature) {
	var inter, union float64
	var shared []feature
	for _, f := range a {
		union += weight[f.kind]
		if slices.Contains(b, f) {
			inter += weight[f.kind]
			shared = append(shared, f)
		}
	}
	for _, f := range b {
		if !slices.Contains(a, f) {
			union += weight[f.kind]
		}
	}
	if linked {
		inter++
		union++
	}
	if union == 0 {
		return 0, nil
	}
	return int(100*inter/union + 0.5), shared
}

// describe renders shared features as `title words: a, b`, `tags: x`,
// `links to: id`, and `link to each other`.
func describe(fs []feature, linked bool) []string {
	var out []string
	for _, k := range []struct{ kind, label string }{{featTitle, "title words"}, {featTag, "tags"}, {featLink, "links to"}} {
		var vs []string
		for _, f := range fs {
			if f.kind == k.kind {
				vs = append(vs, f.value)
			}
		}
		if len(vs) > 0 {
			sort.Strings(vs)
			out = append(out, k.label+": "+strings.Join(vs, ", "))
		}
	}
	if linked {
		out = append(out, "link to each other")
	}
	return out
}

func overgrown(notes []*bundle.Concept, maxObs int) []Finding {
	if maxObs <= 0 {
		return nil
	}
	var out []Finding
	for _, c := range notes {
		if n := len(note.Observations(c.Note.Body)); n >= maxObs {
			out = append(out, Finding{Kind: Overgrown, Notes: []*bundle.Concept{c}, Observations: n})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Observations > out[j].Observations })
	return out
}

func stateOf(c *bundle.Concept) string {
	if v := c.Note.FM.ExtraValue("state"); v != nil {
		return strings.TrimSpace(v.Value)
	}
	return ""
}

func finished(notes []*bundle.Concept) []Finding {
	var out []Finding
	for _, c := range notes {
		if s := stateOf(c); slices.ContainsFunc(FinishedStates, func(f string) bool { return strings.EqualFold(f, s) }) {
			out = append(out, Finding{Kind: Finished, Notes: []*bundle.Concept{c}, State: s})
		}
	}
	sortOldestFirst(out)
	return out
}

func stale(notes []*bundle.Concept, now time.Time, days int) []Finding {
	if days <= 0 {
		return nil
	}
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)
	var out []Finding
	for _, c := range notes {
		threads := 0
		for _, ob := range note.Observations(c.Note.Body) {
			if strings.EqualFold(ob.Category, "open-thread") {
				threads++
			}
		}
		if threads == 0 {
			continue
		}
		at, err := time.Parse(time.RFC3339, strings.TrimSpace(c.Note.FM.ContentTime()))
		if err != nil || !at.Before(cutoff) {
			continue
		}
		out = append(out, Finding{Kind: Stale, Notes: []*bundle.Concept{c}, OpenThreads: threads, Changed: at.UTC().Format("2006-01-02")})
	}
	sortOldestFirst(out)
	return out
}

// sortOldestFirst orders single-note findings by generated.at, oldest first,
// then by ID.
func sortOldestFirst(fs []Finding) {
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i].Notes[0], fs[j].Notes[0]
		ta, tb := a.Note.FM.ContentTime(), b.Note.FM.ContentTime()
		if ta != tb {
			return ta < tb
		}
		return a.ID < b.ID
	})
}
