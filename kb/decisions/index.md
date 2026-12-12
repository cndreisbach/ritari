# Decisions

* [Agent and model in the actor](/decisions/agent-and-model-in-the-actor.md) - Stamp an agent as <agent>/<model> when the model is known; humans never carry a model.
* [Archived notes are screened like live ones](/decisions/archived-notes-are-screened-like-live-ones.md) - Archived notes are screened like live ones.
* [Archiving moves notes into archive subdirectories](/decisions/archiving-moves-notes-into-archive-subdirectories.md) - note archive moves a note to <dir>/archive/, released as a breaking change; collisions are errors and writes skip archived notes.
* [Brief removes hidden spans](/decisions/brief-removes-hidden-spans.md) - brief removes hidden spans and invisible characters from what it prints, and marks the notes it changed.
* [Escape invisible characters in text output](/decisions/escape-invisible-characters-in-text-output.md) - Invisible characters are escaped in text-mode output only; note view and read stay raw.
* [JSON output](/decisions/json-output.md) - Add rit --output json as newline-delimited JSON documents mirroring the flat YAML stream.
* [Link titles are scanned, not flagged](/decisions/link-titles-are-scanned-not-flagged.md) - Link titles and unused reference definitions are scanned for instructions but are not hidden-content on their own.
* [Mark notes by their worst hidden finding](/decisions/mark-notes-by-their-worst-hidden-finding.md) - Results that return note content carry hidden: hidden-instruction or hidden-content, omitted when the note is clean.
* [Note merge deletes the merged note and keeps its prose](/decisions/note-merge-deletes-the-merged-note-and-keeps-its-prose.md) - rit note merge folds one note into another losslessly, redirects links, and deletes the merged-away note; delete --redirect-to ships with it.
* [Pi extension scope](/decisions/pi-extension-scope.md) - Build only the parts of a Pi extension a skill cannot do; no auto-triggered memory writes.
* [pi-ritari lives in this repo](/decisions/pi-ritari-lives-in-this-repo.md) - Ship the Pi extension as pi-ritari/ in the Ritari repo, named pi-ritari on npm, with its version coupled to the CLI release tag.
* [Raw reads warn on stderr](/decisions/raw-reads-warn-on-stderr.md) - note view and read keep stdout byte for byte and print a one-line hidden-content warning on stderr.
* [replace_body keeps structured sections](/decisions/replace-body-keeps-structured-sections.md) - note edit --op replace_body replaces only the document and keeps frontmatter, Observations, Relations, and derived footnotes.
* [rit survey is a command, not lint rules](/decisions/rit-survey-is-a-command-not-lint-rules.md) - Consolidation candidates come from a read-only rit survey command with four kinds, not from new lint warnings.
* [ritari-dream replaces ritari-reflect](/decisions/ritari-dream-replaces-ritari-reflect.md) - Rename ritari-reflect to ritari-dream with a light pass and a deep pass, keeping three skills.
* [Session-start hooks](/decisions/session-start-hooks.md) - rit install hooks writes project-scoped hooks that run the read-only rit brief at session start.
* [Skill set after routing review](/decisions/skill-set-after-routing-review.md) - Keep ritari, ritari-ingest and ritari-reflect; fold the rest into references; move session start/end out of routing.
* [Sources are updated by ID with note edit flags](/decisions/sources-are-updated-by-id-with-note-edit-flags.md) - note edit --source-id updates a source in place, using flags rather than an op, so --op stays body-only.
* [Task notes are for ongoing efforts](/decisions/task-notes-are-for-ongoing-efforts.md) - Create a task only for an ongoing effort with context to preserve for resumption; one-off requests get a daily outcome.
* [The package owns brief injection](/decisions/the-package-owns-brief-injection.md) - The pi-ritari package injects rit brief; the generated .pi/extensions hook is the no-npm fallback, never both.
* [Touched names targets that no longer exist](/decisions/touched-names-targets-that-no-longer-exist.md) - A daily refresh keeps a touched entry whose target is gone as plain text with its historical action, rather than dropping it.
* [Two hidden-content lint rules](/decisions/two-hidden-content-lint-rules.md) - hidden-content warns on hidden content; hidden-instruction warns when hidden text matches the pattern bank. Both are warnings.
* [Website built with Astro Starlight](/decisions/website-built-with-astro-starlight.md) - The public site is an Astro Starlight project in docs/, with a custom theme, a generated command reference, and GitHub Pages deployment.
* [Writes warn only about hidden content they add](/decisions/writes-warn-only-about-hidden-content-they-add.md) - note write, note edit, and daily report only the screen findings a write introduces; lint reports everything.
