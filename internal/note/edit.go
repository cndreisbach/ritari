package note

import (
	"fmt"
	"slices"
	"strings"
)

// EditBody applies one `note edit` operation to a body (§5.7).
func EditBody(body, op, content, section, find string, count int) (string, error) {
	switch op {
	case "append":
		return appendToDocument(body, content), nil
	case "prepend":
		return content + "\n" + body, nil
	case "find_replace":
		if find == "" {
			return "", fmt.Errorf("find_replace requires --find")
		}
		n := strings.Count(body, find)
		if n == 0 {
			return "", fmt.Errorf("text not found: %q (only the body is searched, not frontmatter; use `rit note write` or `rit note edit --title/--description/--tags/--resource/--meta` for frontmatter fields)", find)
		}
		if count > 0 && n != count {
			return "", fmt.Errorf("expected %d occurrences of %q, found %d", count, find, n)
		}
		return strings.ReplaceAll(body, find, content), nil
	case "replace_section", "insert_before_section", "insert_after_section":
		if strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(section), "#")) == "" {
			return "", fmt.Errorf("%s requires a section heading", op)
		}
		ls := lines(body)
		start, end, ok := findSection(ls, section)
		if !ok {
			return "", fmt.Errorf("section not found: %q", section)
		}
		c := lines(content)
		switch op {
		case "replace_section":
			if h, _ := parseHeading(ls[start]); isStructured(h.Text) {
				// Observations and Relations sections are written compactly,
				// as note write composes them (§5.3).
				ls = slices.Concat(ls[:start+1], trimBlankEdges(c), []string{""}, ls[end:])
			} else {
				ls = slices.Concat(ls[:start+1], []string{""}, c, []string{""}, ls[end:])
			}
		case "insert_before_section":
			ls = slices.Concat(ls[:start], c, []string{""}, ls[start:])
		case "insert_after_section":
			ls = slices.Concat(ls[:end], c, []string{""}, ls[end:])
		}
		return join(ls), nil
	case "remove_observation":
		if strings.TrimSpace(find) == "" {
			return "", fmt.Errorf("remove_observation requires --find (the observation, written as for --obs)")
		}
		if content != "" {
			return "", fmt.Errorf("remove_observation takes no --content; --find names the observation to remove")
		}
		return removeObservation(body, find, count)
	}
	return "", fmt.Errorf("unknown edit op: %q", op)
}

// isStructured reports whether a heading names an Observations or Relations
// section.
func isStructured(heading string) bool {
	return strings.EqualFold(heading, ObservationsSection) || strings.EqualFold(heading, RelationsSection)
}

// removeObservation removes the observations in body's Observations sections
// that match find, written as an --obs value: the same category (ignoring
// case) and the same text, ignoring citations. A section left empty goes too.
func removeObservation(body, find string, count int) (string, error) {
	line, err := ComposeObservation(find, nil)
	if err != nil {
		return "", fmt.Errorf("remove_observation: %w", err)
	}
	want, _ := ParseObservation(line)
	wantText, _ := stripRefs(want.Raw)
	wantText = strings.TrimSpace(wantText)
	ls := lines(body)
	in := sectionMask(ls, ObservationsSection)
	var out []string
	n := 0
	for i, l := range ls {
		if in[i] {
			if o, ok := ParseObservation(l); ok && strings.EqualFold(o.Category, want.Category) {
				if text, _ := stripRefs(o.Raw); strings.TrimSpace(text) == wantText {
					n++
					continue
				}
			}
		}
		out = append(out, l)
	}
	if n == 0 {
		return "", fmt.Errorf("no observation matches %q (looked for [%s] %s in the Observations sections)", find, want.Category, wantText)
	}
	if count > 0 && n != count {
		return "", fmt.Errorf("expected %d observations matching %q, found %d", count, find, n)
	}
	return join(removeEmptySections(out, ObservationsSection)), nil
}

// removeEmptySections drops every section named name (at any level) that
// holds only blank lines, with the blank lines around it.
func removeEmptySections(ls []string, name string) []string {
	for i := len(ls) - 1; i >= 0; i-- {
		h, ok := parseHeading(ls[i])
		if !ok || !strings.EqualFold(h.Text, name) {
			continue
		}
		end := len(ls)
		for j := i + 1; j < len(ls); j++ {
			if h2, ok := parseHeading(ls[j]); ok && h2.Level <= h.Level {
				end = j
				break
			}
		}
		if len(trimBlankEdges(slices.Clone(ls[i+1:end]))) == 0 {
			ls = slices.Concat(ls[:i], ls[end:])
		}
	}
	return trimBlankEdges(ls)
}

// appendToDocument adds content at the end of the body's document (§5.7):
// directly after its last line, as a plain append would, but before any
// Observations or Relations sections that follow it.
func appendToDocument(body, content string) string {
	ls := lines(body)
	kept := sectionMask(ls, ObservationsSection, RelationsSection)
	last := -1
	for i, l := range ls {
		if !kept[i] && strings.TrimSpace(l) != "" {
			last = i
		}
	}
	if !slices.Contains(kept[last+1:], true) {
		if body != "" && !strings.HasSuffix(body, "\n") {
			body += "\n"
		}
		return body + content + "\n"
	}
	out := slices.Concat(ls[:last+1], trimBlank(lines(content+"\n")), []string{""}, trimBlankEdges(ls[last+1:]))
	return join(out)
}

// AppendNarrative adds paragraphs at the end of the prose before the first
// heading, leaving everything under headings untouched.
func AppendNarrative(body string, paras []string) string {
	if len(paras) == 0 {
		return body
	}
	ls := lines(body)
	h := len(ls)
	for i, l := range ls {
		if _, ok := parseHeading(l); ok {
			h = i
			break
		}
	}
	out := trimBlank(ls[:h])
	for _, p := range paras {
		if len(out) > 0 {
			out = append(out, "")
		}
		out = append(out, p)
	}
	if h < len(ls) {
		out = append(append(out, ""), ls[h:]...)
	}
	return join(out)
}

// SetSection replaces the named section wholesale with `# name` and items,
// creating it at the end of the body if missing, or removing it when items is
// empty.
func SetSection(body, name string, items []string) string {
	ls := lines(body)
	var section []string
	if len(items) > 0 {
		section = append([]string{"# " + name}, items...)
	}
	before, after := trimBlank(ls), []string(nil)
	if start, end, ok := findSection(ls, name); ok {
		before, after = trimBlank(ls[:start]), ls[end:]
	}
	out := before
	for _, part := range [][]string{section, after} {
		if len(part) == 0 {
			continue
		}
		if len(out) > 0 {
			out = append(out, "")
		}
		out = append(out, part...)
	}
	return join(out)
}

func trimBlank(ls []string) []string {
	ls = slices.Clone(ls)
	for len(ls) > 0 && strings.TrimSpace(ls[len(ls)-1]) == "" {
		ls = ls[:len(ls)-1]
	}
	return ls
}

// Document is the part of the body that `replace_body` replaces and
// `note view --body` prints (§5.7): the body without its Observations and
// Relations sections or the footnote definitions derived from sources.
func (n *Note) Document() string {
	ls := lines(n.EditableBody())
	kept := sectionMask(ls, ObservationsSection, RelationsSection)
	var doc []string
	for i, l := range ls {
		if !kept[i] {
			doc = append(doc, l)
		}
	}
	return join(trimBlankEdges(doc))
}

// ReplaceDocument is the `replace_body` edit (§5.7): content becomes the
// note's document, followed by the note's existing Observations and Relations
// sections in their original order.
func (n *Note) ReplaceDocument(content string) error {
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("replace_body requires --content (the new document)")
	}
	if fm, _, ok := split(content); ok {
		if parsed, err := parseFrontmatter(fm); err == nil && (parsed.Type != "" || parsed.Title != "") {
			return fmt.Errorf("replace_body content starts with a frontmatter block; pass only the document (rit note view --body prints it)")
		}
	}
	for _, h := range Headings(content) {
		if strings.EqualFold(h.Text, ObservationsSection) || strings.EqualFold(h.Text, RelationsSection) {
			return fmt.Errorf("replace_body content has a %q section, but the note keeps its own; add observations with rit note write --obs and relations with --rel", h.Text)
		}
	}
	doc, err := n.withoutDerivedDefs("replace_body", "document's", content)
	if err != nil {
		return err
	}
	out := trimBlankEdges(doc)
	ls := lines(n.EditableBody())
	kept := sectionMask(ls, ObservationsSection, RelationsSection)
	for i := 0; i < len(ls); {
		if !kept[i] {
			i++
			continue
		}
		j := i
		for j < len(ls) && kept[j] {
			j++
		}
		out = append(append(out, ""), trimBlank(ls[i:j])...)
		i = j
	}
	n.Body = join(out)
	return nil
}

func trimBlankEdges(ls []string) []string {
	for len(ls) > 0 && strings.TrimSpace(ls[0]) == "" {
		ls = ls[1:]
	}
	return trimBlank(ls)
}

// withoutDerivedDefs returns content's lines without the footnote definitions
// derived from the note's sources, refusing a definition that reuses a
// source's label for anything else (§5.7).
func (n *Note) withoutDerivedDefs(op, owner, content string) ([]string, error) {
	derived := map[string]string{}
	for _, d := range derivedDefs(n.FM.Sources) {
		label := footnoteDefRe.FindStringSubmatch(d)[1]
		derived[label] = d
	}
	var doc []string
	for _, l := range lines(content) {
		if m := footnoteDefRe.FindStringSubmatch(l); m != nil {
			if want, ok := derived[m[1]]; ok {
				if strings.TrimSpace(l) != want {
					return nil, fmt.Errorf("%s content defines footnote [^%s], but [^%s] is this note's source %s; renumber the %s own footnotes, or cite the source with [^%s] and leave its definition out", op, m[1], m[1], m[1], owner, m[1])
				}
				continue
			}
		}
		doc = append(doc, l)
	}
	return doc, nil
}

// ReplaceNarrative is the `replace_narrative` edit for daily notes (§5.7):
// content becomes the narrative, the prose before the first heading, and
// every section from the first heading on is kept verbatim.
func (n *Note) ReplaceNarrative(content string) error {
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("replace_narrative requires --content (the new narrative)")
	}
	if hs := Headings(content); len(hs) > 0 {
		return fmt.Errorf("replace_narrative content has a heading (%q), but the narrative is the prose before the first heading and the note keeps its sections; pass only the prose", hs[0].Text)
	}
	doc, err := n.withoutDerivedDefs("replace_narrative", "narrative's", content)
	if err != nil {
		return err
	}
	out := trimBlankEdges(doc)
	ls := lines(n.EditableBody())
	for i, l := range ls {
		if _, ok := parseHeading(l); ok {
			out = append(append(out, ""), trimBlank(ls[i:])...)
			break
		}
	}
	n.Body = join(out)
	return nil
}
