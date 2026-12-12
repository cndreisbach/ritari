# Ritari

Ritari (`rit`) gives AI agents a long-term memory. An agent forgets everything
when a conversation ends; Ritari keeps what it learned in a knowledge base that
survives between sessions and can be searched, linked, and added to as the agent
works. People can use it too.

The knowledge base is a directory of plain markdown files in the
[Open Knowledge Format (OKF) v0.2](https://github.com/GoogleCloudPlatform/open-knowledge-format/blob/main/SPEC.md):
one file per note, with YAML frontmatter on top. There is no database. Search
results, the link graph, and directory listings are computed from the files every
time, so you can read, edit, diff, and commit the knowledge base like any other
text.

**Documentation: <https://cndreisbach.github.io/ritari/>** — what it is and why,
install, a quick start, using it with an agent, maintaining a knowledge base, and
a generated command reference.

## Install

With Homebrew (the formula builds from source, so it pulls in Go):

```bash
brew tap cndreisbach/ritari https://github.com/cndreisbach/ritari
brew install ritari
```

With Go 1.26.9 or later:

```bash
go install github.com/cndreisbach/ritari/cmd/rit@latest
```

## Quick start

```bash
rit project init work ~/notes/work --default

rit note write --title "Auth uses JWT" --type decision \
  --description "Stateless auth via short-lived JWTs." \
  --obs "decision: Use JWT for stateless auth" \
  --source "PR #1234 https://github.com/acme/api/pull/1234"

rit search jwt
rit note read "Auth uses JWT"
```

The type decides the directory and the title the file name, so the note lands at
`decisions/auth-uses-jwt.md`. Writing to the same title again adds to it instead
of duplicating it.

## With an agent

```bash
rit install skills
rit -p work install hooks --agent claude
```

The skills teach an agent to search before writing, keep daily notes and task
notes, and consolidate what it learned; the hook briefs it at the start of every
session in that project.
[The docs](https://cndreisbach.github.io/ritari/) explain both.

## Development

```bash
mise install
mise run setup        # build rit, register kb/ as the ritari project
mise run test
mise run docs:build   # the website, from docs/
```

[SPECIFICATION.md](SPECIFICATION.md) defines Ritari's behavior: file formats,
commands, output, and error messages, and it wins where prose disagrees with it.
[AGENTS.md](AGENTS.md) covers the code layout, conventions, and release process;
`docs/` holds the website's prose and is canonical for user documentation.

Commits follow [Conventional Commits](https://www.conventionalcommits.org/).
Merging to `main` runs the tests, then publishes a release whose version comes
from those commit messages and updates the Homebrew formula.

## License

[MIT](LICENSE)
