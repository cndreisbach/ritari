package note

import (
	"slices"
	"strings"
)

// AbsorbResult reports what folding one note into another did.
type AbsorbResult struct {
	AddedObs     int
	AddedRels    int
	AddedSources int
	// SkippedKeys are frontmatter keys of the absorbed note that the target
	// does not have and that were not carried over.
	SkippedKeys []string
}

// Absorb folds other into n, for `note merge` (§9.10). Links in both notes
// must already be bundle-absolute, with other's links to itself pointing at
// selfID. Nothing is lost:
//
//   - other's sources join n's, each allocated as a single write would (§3.7),
//     and every citation of them is renumbered;
//   - other's observations are added with their own citations; one matching an
//     existing observation unions its citations into that line (§5.3);
//   - other's relation lines are added unless already present; relations to
//     selfID itself are dropped;
//   - other's document (its prose) is appended to n's under a heading with its
//     title;
//   - tags are unioned, and a blank description or resource is filled in.
//
// n keeps its own title, type, description, resource, metadata, and
// verification entries.
func (n *Note) Absorb(other *Note, otherTitle, selfID string) AbsorbResult {
	var res AbsorbResult
	before := n.EditableBody()

	// Sources: one at a time, so each keeps its own id mapping.
	renumber := map[string]string{}
	body := before
	for _, s := range other.FM.Sources {
		srcs, ids, added := AddSources(n.FM.Sources, body, []Source{s})
		n.FM.Sources = srcs
		res.AddedSources += added
		if len(ids) == 1 {
			renumber[s.ID] = ids[0]
		}
	}
	remap := func(text string) string {
		return footnoteRefRe.ReplaceAllStringFunc(text, func(m string) string {
			if id, ok := renumber[m[2:len(m)-1]]; ok {
				return "[^" + id + "]"
			}
			return m
		})
	}

	// Prose goes at the end of the document, under a heading.
	if doc := strings.TrimSpace(other.Document()); doc != "" {
		heading := otherTitle
		if strings.EqualFold(heading, ObservationsSection) || strings.EqualFold(heading, RelationsSection) {
			heading = "From " + heading
		}
		content := "# " + heading + "\n\n" + remap(doc)
		if strings.TrimSpace(n.Document()) != "" {
			content = "\n" + content
		}
		body = appendToDocument(body, content)
	}

	// Observations keep their own citations.
	var obs []string
	for _, o := range Observations(other.Body) {
		text, refs := stripRefs(o.Raw)
		line := "- [" + o.Category + "] " + strings.TrimSpace(text)
		for _, r := range refs {
			if id, ok := renumber[r]; ok {
				r = id
			}
			line += " [^" + r + "]"
		}
		obs = append(obs, line)
	}

	// Relation lines, without relations to the target itself.
	var rels []string
	ls := lines(other.EditableBody())
	in := sectionMask(ls, RelationsSection)
	for i, l := range ls {
		if !in[i] || strings.TrimSpace(l) == "" {
			continue
		}
		if _, ok := parseHeading(l); ok {
			continue
		}
		if rs := Relations(l, selfID); len(rs) == 1 && rs[0].Target == selfID {
			continue
		}
		rels = append(rels, strings.TrimSpace(l))
	}

	body, res.AddedObs, res.AddedRels = MergeBody(body, obs, rels)
	n.Body = body

	for _, t := range other.FM.Tags {
		if !slices.Contains(n.FM.Tags, t) {
			n.FM.Tags = append(n.FM.Tags, t)
		}
	}
	if strings.TrimSpace(n.FM.Description) == "" {
		n.FM.Description = other.FM.Description
	}
	if strings.TrimSpace(n.FM.Resource) == "" {
		n.FM.Resource = other.FM.Resource
	}
	for _, e := range other.FM.Extra {
		if n.FM.ExtraValue(e.Key) == nil && !slices.Contains(res.SkippedKeys, e.Key) {
			res.SkippedKeys = append(res.SkippedKeys, e.Key)
		}
	}
	return res
}

// DropRelationsTo removes the relation lines in body's Relations sections whose
// link targets the concept target, resolving links relative to selfID. It
// returns the new body and the number of lines removed.
func DropRelationsTo(body, selfID, target string) (string, int) {
	ls := lines(body)
	in := sectionMask(ls, RelationsSection)
	var out []string
	dropped := 0
	for i, l := range ls {
		if in[i] {
			if rs := Relations(l, selfID); len(rs) == 1 && rs[0].Target == target {
				dropped++
				continue
			}
		}
		out = append(out, l)
	}
	if dropped == 0 {
		return body, 0
	}
	// A Relations section left with nothing in it goes too.
	if start, end, ok := findSection(out, RelationsSection); ok && len(trimBlank(slices.Clone(out[start+1:end]))) == 0 {
		out = slices.Concat(out[:start], out[end:])
		out = trimBlankEdges(out)
	}
	return join(out), dropped
}

// DedupeRelations removes relation-section lines that repeat an earlier one
// exactly (ignoring surrounding space). It returns the new body and the
// number of lines removed.
func DedupeRelations(body string) (string, int) {
	ls := lines(body)
	in := sectionMask(ls, RelationsSection)
	var out, seen []string
	removed := 0
	for i, l := range ls {
		t := strings.TrimSpace(l)
		if in[i] && t != "" {
			if _, isH := parseHeading(l); !isH {
				if slices.Contains(seen, t) {
					removed++
					continue
				}
				seen = append(seen, t)
			}
		}
		out = append(out, l)
	}
	if removed == 0 {
		return body, 0
	}
	return join(out), removed
}
