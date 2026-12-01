# Archived Tasks

* [Build the pi-ritari package](/tasks/archive/build-the-pi-ritari-package.md) - Ship the Pi extension as an in-repo npm package with typed tools, brief injection, and JSON CLI output.
* [Check links to non-markdown files by existence](/tasks/archive/check-links-to-non-markdown-files-by-existence.md) - rit lint reports links to existing images and other files as dangling, and never checks links into sources/.
* [Detect Pi as an agent](/tasks/archive/detect-pi-as-an-agent.md) - Recognize the Pi coding agent in actor detection instead of falling back to the configured author.
* [Implement archive subdirectories](/tasks/archive/implement-archive-subdirectories.md) - Make note archive move notes into <dir>/archive/, with resolution, write, index, lint, spec, and skill changes.
* [Implement note merge and delete redirect](/tasks/archive/implement-note-merge-and-delete-redirect.md) - Add rit note merge <from> <into> and rit note delete --redirect-to, with spec, skill, and test changes.
* [Implement rit survey](/tasks/archive/implement-rit-survey.md) - Add the read-only rit survey command that lists consolidation candidates for the dream skill.
* [Make reserved-name tests portable to case-insensitive filesystems](/tasks/archive/make-reserved-name-tests-portable-to-case-insensitive-filesystems.md) - Two tests cannot build their fixtures on APFS, so go test ./... is red on default macOS.
* [Mark notes with hidden content in read, search, context, and brief](/tasks/archive/mark-notes-with-hidden-content-in-read-search-context-and-brief.md) - Phase 3 of hidden-instruction screening: a hidden field on results that return note content, a stderr warning on raw reads, and hidden spans removed from brief.
* [Match reserved file names exactly](/tasks/archive/match-reserved-file-names-exactly.md) - Recognize only lowercase index.md and log.md as reserved, and lint case variants on case-insensitive file systems.
* [Normalize the configured author identity](/tasks/archive/normalize-the-configured-author-identity.md) - A bare author such as cndreisbach is stamped verbatim and looks like an agent name.
* [Reserve task notes for ongoing efforts](/tasks/archive/reserve-task-notes-for-ongoing-efforts.md) - Change the skill guidance so task notes are for ongoing efforts that need resumption context, per GitHub issue 12.
* [Screen notes for hidden content and instructions](/tasks/archive/screen-notes-for-hidden-content-and-instructions.md) - Phase 1 and 2 of hidden-instruction screening: hidden-content and hidden-instruction lint rules, write warnings, and escaping in text output.
* [Stop flagging links to index files as dangling](/tasks/archive/stop-flagging-links-to-index-files-as-dangling.md) - Links to index.md/log.md are valid OKF but rit's graph and lint treat them as dangling.
* [Store whole documents in Ritari](/tasks/archive/store-whole-documents-in-ritari.md) - Make it easy for agents to keep plans, reports, and handoffs in Ritari in full: replace_body, hashes, and skill guidance.
* [Test against the upstream OKF example bundles](/tasks/archive/test-against-the-upstream-okf-example-bundles.md) - Vendor the four bundles from Google's OKF spec repo as test fixtures and check rit reads, lints, and searches them correctly.
* [Treat malformed frontmatter fields as warnings](/tasks/archive/treat-malformed-frontmatter-fields-as-warnings.md) - A known field with the wrong shape should be ignored and reported, not make the whole note unparseable.
