package bundle

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/cndreisbach/ritari/internal/note"
	"github.com/cndreisbach/ritari/internal/screen"
)

// saveNote renders n and writes it to the concept's file if it changed.
func (b *Bundle) saveNote(rel string, n *note.Note) error {
	_, err := writeIfChanged(b.Abs(rel), note.Render(n))
	return err
}

// screenFile screens a note file's bytes; nil when it does not parse.
func screenFile(data []byte) []screen.Finding {
	n, err := note.Parse(data)
	if err != nil {
		return nil
	}
	return screen.Note(n)
}

// screenDisk screens the note file at rel as it is on disk now, before a
// write replaces it; nil when there is none.
func (b *Bundle) screenDisk(rel string) []screen.Finding {
	data, err := os.ReadFile(b.Abs(rel))
	if err != nil {
		return nil
	}
	return screenFile(data)
}

// withScreen appends to a write's warning the screen findings that the write
// introduces: those in the file as it will be written (data) that were not
// in it before (§8.1). Findings never stop the write.
func withScreen(warning string, before []screen.Finding, data []byte) string {
	parts := []string{}
	if warning != "" {
		parts = append(parts, warning)
	}
	if w := screen.Warning(screen.New(before, screenFile(data))); w != "" {
		parts = append(parts, w)
	}
	return strings.Join(parts, "; ")
}

// Hash is the content hash of a note file: lowercase hex SHA-256 of its bytes.
func Hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// checkHash fails unless the concept's file on disk has the expected hash.
func (b *Bundle) checkHash(c *Concept, want string) error {
	data, err := os.ReadFile(b.Abs(c.Path))
	if err != nil {
		return err
	}
	if got := Hash(data); !strings.EqualFold(strings.TrimSpace(want), got) {
		return fmt.Errorf("note %q changed since it was read (expected hash %s, found %s); read it again and reapply the change", c.ID, strings.TrimSpace(want), got)
	}
	return nil
}

// EditOpts are the inputs of `note edit`. Nil pointers mean "not given".
type EditOpts struct {
	Op          string
	Content     string
	Section     string
	Find        string
	Count       int
	Title       *string
	Description *string
	Resource    *string
	Tags        *[]string
	Meta        [][2]string
	// SourceID selects the source that SourceResource and SourceTitle set.
	SourceID       string
	SourceResource *string
	SourceTitle    *string
	ExpectHash     string
	DryRun         bool
}

// Result is the common outcome of a single-note operation.
type Result struct {
	Status   string
	ID       string
	Path     string // absolute
	Warning  string
	Hash     string // of the file as written; edit only
	Rendered string // dry-run only
	// From is the note's ID before the operation; archive and unarchive only.
	From string
	// RewroteLinksIn lists the notes whose links followed the note when it
	// moved; archive and unarchive only.
	RewroteLinksIn []string
}

// Edit implements `note edit` (§9.7).
func Edit(root string, env Env, ref string, o EditOpts) (Result, error) {
	setsSource := o.SourceResource != nil || o.SourceTitle != nil
	if setsSource && o.SourceID == "" {
		return Result{}, fmt.Errorf("--source-resource and --source-title need --source-id")
	}
	if o.SourceID != "" && !setsSource {
		return Result{}, fmt.Errorf("--source-id needs --source-resource or --source-title")
	}
	if o.Op == "" && o.Title == nil && o.Description == nil && o.Resource == nil && o.Tags == nil && len(o.Meta) == 0 && !setsSource {
		return Result{}, fmt.Errorf("nothing to do: pass --op for a body edit, --title/--description/--tags/--resource/--meta to set frontmatter, or --source-id with --source-resource/--source-title to update a source")
	}
	var res Result
	err := Update(root, env, func(b *Bundle) ([]Event, error) {
		c, err := b.Resolve(ref)
		if err != nil {
			return nil, err
		}
		if o.ExpectHash != "" {
			if err := b.checkHash(c, o.ExpectHash); err != nil {
				return nil, err
			}
		}
		n := c.Note
		var warning string
		if o.Op == "replace_body" {
			if c.IsDaily() {
				return nil, fmt.Errorf("replace_body does not apply to daily notes; revise the narrative with --op replace_narrative, or add to it with rit daily --note")
			}
			before, rels := n.EditableBody(), note.Relations(n.Body, c.ID)
			if err := n.ReplaceDocument(o.Content); err != nil {
				return nil, err
			}
			if n.EditableBody() != before {
				n.Restamp(env.Actor, env.Stamp())
			}
			warning = lostRelations(o.Op, rels, note.Relations(n.Body, c.ID))
		} else if o.Op == "replace_narrative" {
			if !c.IsDaily() {
				return nil, fmt.Errorf("replace_narrative applies only to daily notes; revise another note's document with --op replace_body")
			}
			before, rels := n.EditableBody(), note.Relations(n.Body, c.ID)
			if err := n.ReplaceNarrative(o.Content); err != nil {
				return nil, err
			}
			if n.EditableBody() != before {
				n.Restamp(env.Actor, env.Stamp())
			}
			warning = lostRelations(o.Op, rels, note.Relations(n.Body, c.ID))
		} else if o.Op != "" {
			before := n.EditableBody()
			body, err := note.EditBody(before, o.Op, o.Content, o.Section, o.Find, o.Count)
			if err != nil {
				return nil, err
			}
			n.Body = body
			if body != before {
				n.Restamp(env.Actor, env.Stamp())
			}
		}
		if o.Title != nil {
			n.FM.Title = *o.Title
		}
		if o.Description != nil {
			n.FM.Description = *o.Description
		}
		if o.Resource != nil {
			n.FM.Resource = *o.Resource
		}
		if o.Tags != nil {
			n.FM.Tags = *o.Tags
		}
		for _, kv := range o.Meta {
			n.FM.SetExtra(kv[0], kv[1])
		}
		if setsSource {
			changed, err := note.UpdateSource(n.FM.Sources, c.ID, o.SourceID, o.SourceResource, o.SourceTitle)
			if err != nil {
				return nil, err
			}
			if changed {
				n.Restamp(env.Actor, env.Stamp())
			}
		}
		n.FillGenerated(env.Actor, env.Stamp())
		data := note.Render(n)
		warning = withScreen(warning, b.screenDisk(c.Path), data)
		if o.DryRun {
			res = Result{Status: "dry-run", ID: c.ID, Warning: warning, Rendered: string(data)}
			return nil, nil
		}
		if _, err := writeIfChanged(b.Abs(c.Path), data); err != nil {
			return nil, err
		}
		res = Result{Status: "updated", ID: c.ID, Path: b.Abs(c.Path), Warning: warning, Hash: Hash(data)}
		return []Event{{Action: ActUpdate, ID: c.ID, Title: titleOf(n, c.ID)}}, nil
	})
	return res, err
}

// lostRelations describes the relations in before that are missing from
// after, or returns "" if none are.
func lostRelations(op string, before, after []note.Relation) string {
	var lost []string
	for _, r := range before {
		if !slices.ContainsFunc(after, func(a note.Relation) bool { return a.Type == r.Type && a.Href == r.Href }) {
			target := r.Target
			if target == "" {
				target = r.Href
			}
			lost = append(lost, r.Type+" -> "+target)
		}
	}
	if len(lost) == 0 {
		return ""
	}
	return fmt.Sprintf("%s removed %d relation(s) written outside the Relations section: %s; add back any you need with rit note write --rel",
		op, len(lost), strings.Join(lost, ", "))
}

// VerifyResult reports a verification.
type VerifyResult struct {
	Result
	By    string
	Trust string
}

// Verify implements `note verify` (§9.8).
func Verify(root string, env Env, ref, by string) (VerifyResult, error) {
	if by == "" {
		by = env.Actor
	}
	var res VerifyResult
	err := Update(root, env, func(b *Bundle) ([]Event, error) {
		c, err := b.Resolve(ref)
		if err != nil {
			return nil, err
		}
		n := c.Note
		n.FM.Verified = append(n.FM.Verified, note.Stamp{By: by, At: env.Stamp()})
		n.FillGenerated(env.Actor, env.Stamp())
		if err := b.saveNote(c.Path, n); err != nil {
			return nil, err
		}
		res = VerifyResult{Result: Result{Status: "verified", ID: c.ID, Path: b.Abs(c.Path)}, By: by, Trust: n.FM.Trust()}
		return []Event{{Action: ActUpdate, ID: c.ID, Title: titleOf(n, c.ID)}}, nil
	})
	return res, err
}

// SetArchived implements `note archive` and `note unarchive` (§9.10). Archiving
// moves a note into the archive subdirectory of its directory, and restoring
// moves it back out (§5.6); a daily note, or one already in the right place,
// stays where it is.
func SetArchived(root string, env Env, ref string, archived bool) (Result, error) {
	var res Result
	err := Update(root, env, func(b *Bundle) ([]Event, error) {
		c, err := b.Resolve(ref)
		if err != nil {
			return nil, err
		}
		n := c.Note
		switch {
		case archived && n.FM.Archived:
			return nil, fmt.Errorf("%s is already archived", c.ID)
		case !archived && !n.FM.Archived:
			return nil, fmt.Errorf("%s is not archived", c.ID)
		}
		newRel := c.Path
		if !c.IsDaily() {
			switch {
			case archived && !c.InArchiveDir():
				newRel = ArchivedPath(c.Path)
			case !archived && c.InArchiveDir():
				newRel = RestoredPath(c.Path)
			}
		}
		newID := idOf(newRel)
		if newRel != c.Path {
			verb := "archive"
			if !archived {
				verb = "restore"
			}
			if _, err := os.Stat(b.Abs(newRel)); err == nil {
				return nil, fmt.Errorf("cannot %s %s: %s already exists; move one of them first (rit note move)", verb, c.ID, newID)
			} else if !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		}
		n.FM.Archived = archived
		n.FillGenerated(env.Actor, env.Stamp())
		if err := b.saveNote(c.Path, n); err != nil {
			return nil, err
		}
		rewrote := []string{}
		if newRel != c.Path {
			if rewrote, err = b.relocate(c, newRel); err != nil {
				return nil, err
			}
		}
		status, action := "archived", ActArchive
		if !archived {
			status, action = "restored", ActRestore
		}
		res = Result{Status: status, ID: newID, Path: b.Abs(newRel), From: c.ID, RewroteLinksIn: rewrote}
		e := Event{Action: action, ID: newID, Title: titleOf(n, newID)}
		if newID != c.ID {
			e.Detail = "was " + c.ID
		}
		return []Event{e}, nil
	})
	return res, err
}

// DeleteResult reports a deletion.
type DeleteResult struct {
	Result
	BrokeLinksIn []string
	// RedirectedTo is the note inbound links now point at, if any.
	RedirectedTo      string
	RedirectedLinksIn []string
}

// Delete implements `note delete` (§9.10). With redirectTo, links and sources
// that pointed at the note are pointed at that note instead.
func Delete(root string, env Env, ref, redirectTo string) (DeleteResult, error) {
	var res DeleteResult
	err := Update(root, env, func(b *Bundle) ([]Event, error) {
		c, err := b.Resolve(ref)
		if err != nil {
			return nil, err
		}
		var target *Concept
		if redirectTo != "" {
			if target, err = b.Resolve(redirectTo); err != nil {
				return nil, err
			}
			if target.ID == c.ID {
				return nil, fmt.Errorf("cannot redirect %s to itself", c.ID)
			}
		}
		inbound := others(b.Graph().In[c.ID], c.ID)
		res = DeleteResult{Result: Result{Status: "deleted", ID: c.ID, Path: b.Abs(c.Path)}, BrokeLinksIn: inbound, RedirectedLinksIn: []string{}}
		e := Event{Action: ActDelete, ID: c.ID}
		if target != nil {
			ids := others(referrers(b, c.ID), c.ID)
			if err := b.redirect(c.ID, target.ID, ids); err != nil {
				return nil, err
			}
			res.BrokeLinksIn, res.RedirectedTo, res.RedirectedLinksIn = []string{}, target.ID, ids
			e.Detail = "redirected to " + target.ID
		}
		if err := os.Remove(b.Abs(c.Path)); err != nil {
			return nil, err
		}
		return []Event{e}, nil
	})
	return res, err
}

// others returns ids sorted, without self.
func others(ids []string, self string) []string {
	out := []string{}
	for _, id := range ids {
		if id != self {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// MoveResult reports a move.
type MoveResult struct {
	From           string
	To             string
	RewroteLinksIn []string
}

// Move implements `note move` (§9.9).
func Move(root string, env Env, ref, dest string) (MoveResult, error) {
	var res MoveResult
	err := Update(root, env, func(b *Bundle) ([]Event, error) {
		c, err := b.Resolve(ref)
		if err != nil {
			return nil, err
		}
		newRel := strings.TrimPrefix(path.Clean("/"+filepath.ToSlash(dest)), "/")
		if !strings.HasSuffix(strings.ToLower(newRel), ".md") {
			newRel += ".md"
		}
		newID := idOf(newRel)
		if newID == c.ID {
			return nil, fmt.Errorf("note %s is already there", c.ID)
		}
		if _, err := os.Stat(b.Abs(newRel)); err == nil {
			return nil, fmt.Errorf("destination already exists: %s", newID)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		rewrote, err := b.relocate(c, newRel)
		if err != nil {
			return nil, err
		}
		res = MoveResult{From: c.ID, To: newID, RewroteLinksIn: rewrote}
		return []Event{{Action: ActMove, ID: newID, Title: c.Title(), Detail: "was " + c.ID}}, nil
	})
	return res, err
}

// relocate moves c's file to newRel, which must be free, and rewrites links to
// it: its own relative links, and every inbound link and source. It returns the
// IDs of the notes whose links it rewrote, sorted.
func (b *Bundle) relocate(c *Concept, newRel string) ([]string, error) {
	newID := idOf(newRel)
	inbound := referrers(b, c.ID)
	if err := os.MkdirAll(filepath.Dir(b.Abs(newRel)), 0o755); err != nil {
		return nil, err
	}
	if err := os.Rename(b.Abs(c.Path), b.Abs(newRel)); err != nil {
		return nil, err
	}
	// The moved note's own relative links would break: make them absolute,
	// and point any self-links at the new location.
	if err := rewriteLinks(b.Abs(newRel), func(href string) (string, bool) {
		if target, ok := note.ResolveLink(href, c.ID); ok && target == c.ID {
			return "/" + newID + ".md" + fragment(href), true
		}
		if p, ok := note.BundlePath(href, c.ID); ok && !strings.HasPrefix(href, "/") {
			return "/" + p + fragment(href), true
		}
		return "", false
	}); err != nil {
		return nil, err
	}
	rewrote := []string{}
	for _, id := range inbound {
		if id == c.ID {
			continue
		}
		src, ok := b.Get(id)
		if !ok {
			continue
		}
		if err := rewriteLinks(b.Abs(src.Path), func(href string) (string, bool) {
			if target, ok := note.ResolveLink(href, id); ok && target == c.ID {
				return "/" + newID + ".md" + fragment(href), true
			}
			return "", false
		}); err != nil {
			return nil, err
		}
		rewrote = append(rewrote, id)
	}
	sort.Strings(rewrote)
	return rewrote, nil
}

// referrers lists the notes that link to id or cite it as a source. A source
// need not have a link in the body: another tool's may have no footnote at all.
func referrers(b *Bundle, id string) []string {
	ids := slices.Clone(b.Graph().In[id])
	for _, c := range b.Concepts {
		if slices.Contains(ids, c.ID) {
			continue
		}
		for _, s := range c.Note.FM.Sources {
			if target, ok := note.ResolveLink(s.Resource, c.ID); ok && note.Followable(s.Resource) && target == id {
				ids = append(ids, c.ID)
				break
			}
		}
	}
	return ids
}

func fragment(href string) string {
	if i := strings.IndexByte(href, '#'); i >= 0 {
		return href[i:]
	}
	return ""
}

// rewriteLinks replaces link destinations in a concept file, and the source
// resources that footnotes are derived from. fn maps a destination as written to
// its replacement. Replacement is keyed on the exact destination text, so
// unrelated links are untouched.
func rewriteLinks(file string, fn func(href string) (string, bool)) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	out, err := rewriteData(data, fn)
	if err != nil {
		return err
	}
	_, err = writeIfChanged(file, out)
	return err
}

// rewriteData is rewriteLinks on a concept file's bytes.
func rewriteData(data []byte, fn func(href string) (string, bool)) ([]byte, error) {
	n, err := note.Parse(data)
	if err != nil {
		return nil, err
	}
	text := string(data)
	for _, l := range note.Links(n.Body) {
		repl, ok := fn(l.Href)
		if !ok || repl == l.Href {
			continue
		}
		text = strings.ReplaceAll(text, "]("+l.Href+")", "]("+repl+")")
		text = strings.ReplaceAll(text, "]: "+l.Href+"\n", "]: "+repl+"\n")
	}
	out := []byte(text)
	if n, err = note.Parse(out); err != nil {
		return nil, err
	}
	changed := false
	for i, s := range n.FM.Sources {
		if !note.Followable(s.Resource) {
			continue
		}
		if repl, ok := fn(s.Resource); ok && repl != s.Resource {
			n.FM.Sources[i].Resource = repl
			changed = true
		}
	}
	if changed {
		out = note.Render(n)
	}
	return out, nil
}

// retarget maps links, written in the note ownerID, that point at the concept
// from to the concept to, keeping any fragment.
func retarget(ownerID, from, to string) func(href string) (string, bool) {
	return func(href string) (string, bool) {
		if target, ok := note.ResolveLink(href, ownerID); ok && target == from {
			return "/" + to + ".md" + fragment(href), true
		}
		return "", false
	}
}

// redirect points every link and source in the notes ids at from to the
// concept to instead. A link whose text was from's title takes to's title. A
// note that is to itself loses its relations to from rather than gaining
// relations to itself.
func (b *Bundle) redirect(from, to string, ids []string) error {
	var oldText, newText string
	if c, ok := b.Get(from); ok {
		oldText = "[" + escapeLinkText(c.Title()) + "](/" + to + ".md"
	}
	if c, ok := b.Get(to); ok {
		newText = "[" + escapeLinkText(c.Title()) + "](/" + to + ".md"
	}
	for _, id := range ids {
		c, ok := b.Get(id)
		if !ok {
			continue
		}
		if id == to {
			n := c.Note
			body, dropped := note.DropRelationsTo(n.EditableBody(), id, from)
			if dropped > 0 {
				n.Body = body
				if err := b.saveNote(c.Path, n); err != nil {
					return err
				}
			}
		}
		file := b.Abs(c.Path)
		if err := rewriteLinks(file, retarget(id, from, to)); err != nil {
			return err
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if oldText != "" && newText != "" {
			data = []byte(strings.ReplaceAll(string(data), oldText, newText))
		}
		// Two relations that now say the same thing become one.
		n, err := note.Parse(data)
		if err != nil {
			return err
		}
		if body, removed := note.DedupeRelations(n.EditableBody()); removed > 0 {
			n.Body = body
			data = note.Render(n)
		}
		if _, err := writeIfChanged(file, data); err != nil {
			return err
		}
	}
	return nil
}
