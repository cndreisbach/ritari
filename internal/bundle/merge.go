package bundle

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/cndreisbach/ritari/internal/note"
)

// MergeResult reports a merge.
type MergeResult struct {
	Status         string // merged, dry-run
	From           string
	Into           string
	Path           string // absolute path of the merged note
	AddedObs       int
	AddedRels      int
	AddedSources   int
	RewroteLinksIn []string
	Warning        string
	Rendered       string // dry-run only
}

// Merge implements `note merge` (§9.10): it folds the note from into the note
// into, points every link and source that named from at into, and deletes from.
func Merge(root string, env Env, fromRef, intoRef string, dryRun bool) (MergeResult, error) {
	var res MergeResult
	err := Update(root, env, func(b *Bundle) ([]Event, error) {
		from, err := b.Resolve(fromRef)
		if err != nil {
			return nil, err
		}
		into, err := b.Resolve(intoRef)
		if err != nil {
			return nil, err
		}
		switch {
		case from.ID == into.ID:
			return nil, fmt.Errorf("cannot merge %s into itself", from.ID)
		case from.IsDaily() || into.IsDaily():
			return nil, fmt.Errorf("daily notes cannot be merged; promote what matters to a typed note instead")
		case into.Note.FM.Archived && !from.Note.FM.Archived:
			return nil, fmt.Errorf("%s is archived; restore it (rit note unarchive %s) before merging a live note into it", into.ID, into.ID)
		}

		// The absorbed note's links become absolute, and its links to itself
		// point at the target.
		fromData, err := os.ReadFile(b.Abs(from.Path))
		if err != nil {
			return nil, err
		}
		fromData, err = rewriteData(fromData, func(href string) (string, bool) {
			if target, ok := note.ResolveLink(href, from.ID); ok && target == from.ID {
				return "/" + into.ID + ".md" + fragment(href), true
			}
			if p, ok := note.BundlePath(href, from.ID); ok && !strings.HasPrefix(href, "/") {
				return "/" + p + fragment(href), true
			}
			return "", false
		})
		if err != nil {
			return nil, err
		}
		fromNote, err := note.Parse(fromData)
		if err != nil {
			return nil, err
		}

		// The target drops its relations to the absorbed note, and its other
		// links to it point at itself.
		n := into.Note
		before := n.EditableBody()
		n.Body, _ = note.DropRelationsTo(before, into.ID, from.ID)
		intoData, err := rewriteData(note.Render(n), retarget(into.ID, from.ID, into.ID))
		if err != nil {
			return nil, err
		}
		if n, err = note.Parse(intoData); err != nil {
			return nil, err
		}

		ab := n.Absorb(fromNote, from.Title(), into.ID)
		if n.EditableBody() != before {
			n.Restamp(env.Actor, env.Stamp())
		}
		n.FillGenerated(env.Actor, env.Stamp())
		var warning string
		if len(ab.SkippedKeys) > 0 {
			warning = fmt.Sprintf("%s keeps its own frontmatter; not carried over from %s: %s", into.ID, from.ID, strings.Join(ab.SkippedKeys, ", "))
		}
		data := note.Render(n)
		warning = withScreen(warning, b.screenDisk(into.Path), data)

		inbound := []string{}
		for _, id := range referrers(b, from.ID) {
			if id != from.ID && id != into.ID {
				inbound = append(inbound, id)
			}
		}
		sort.Strings(inbound)
		res = MergeResult{Status: "merged", From: from.ID, Into: into.ID, Path: b.Abs(into.Path),
			AddedObs: ab.AddedObs, AddedRels: ab.AddedRels, AddedSources: ab.AddedSources,
			RewroteLinksIn: inbound, Warning: warning}
		if dryRun {
			res.Status, res.Path, res.Rendered = "dry-run", "", string(data)
			return nil, nil
		}
		if _, err := writeIfChanged(b.Abs(into.Path), data); err != nil {
			return nil, err
		}
		if err := b.redirect(from.ID, into.ID, inbound); err != nil {
			return nil, err
		}
		if err := os.Remove(b.Abs(from.Path)); err != nil {
			return nil, err
		}
		return []Event{
			{Action: ActMerge, ID: from.ID, Detail: "into " + into.ID},
			{Action: ActUpdate, ID: into.ID, Title: titleOf(n, into.ID)},
		}, nil
	})
	return res, err
}
