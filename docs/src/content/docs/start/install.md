---
title: Install
description: Install rit with Homebrew or Go, create your first knowledge base, and register it.
---

`rit` is a single static binary. Two install paths are supported; both give you
the same tool.

## Homebrew (macOS and Linux)

The formula builds from source, so it pulls in Go as a dependency:

```bash
brew tap cndreisbach/ritari https://github.com/cndreisbach/ritari
brew install ritari
```

The repo is its own tap, which is why the `brew tap` line names the URL
explicitly.

## Go

With Go 1.26.9 or later:

```bash
go install github.com/cndreisbach/ritari/cmd/rit@latest
```

Make sure `$(go env GOPATH)/bin` is on your `PATH`. On Windows this is the
install path too; the tool stores concept IDs with forward slashes everywhere,
so bundles work identically across platforms.

## Check it

```bash
rit version
```

## Create a knowledge base

A **bundle** is a directory of markdown files. `rit project init` creates one,
registers it under a name, and can make it the default:

```bash
rit project init work ~/notes/work --default
```

Registration is per user, in `~/.config/ritari/config.yaml`; the notes stay
where you put them. With a default set, every command works without naming the
project.

Already have a bundle, or cloned one from git?

```bash
rit project add work ~/notes/work
rit project list
rit project default work
rit project remove work      # unregisters; the files are untouched
```

## Pick a project per command

Any command takes `-p/--project NAME`. The lookup order is the flag, then the
`RITARI_PROJECT` environment variable, then the registry's default:

```bash
rit -p work search auth
RITARI_PROJECT=work rit brief
```

## Give it to your agent

The tool is useful on its own. An agent needs the skills that teach it the
workflow, and optionally a hook that briefs it at the start of a session:

```bash
rit install skills                  # ~/.agents/skills
rit install skills --agent claude   # ~/.claude/skills

cd ~/src/my-app
rit -p work install hooks --agent claude
```

[Hooks and skills](../../guides/with-your-agent/) explains what gets installed and
how to keep it current. On Pi, install the package instead: `pi install
npm:pi-ritari`.

## Upgrading

```bash
brew upgrade ritari        # or: go install github.com/cndreisbach/ritari/cmd/rit@latest
rit install skills --force --cleanup
```

The second command is not optional if you use the skills: it brings installed
skill files up to date and removes ones this version no longer ships. `rit`
warns when an installed skill file differs from the one this version ships.

Your notes need no migration. The bundle is OKF v0.2, and readers tolerate
frontmatter keys they do not know, so a bundle written by one version stays
readable by another.

Next: [five minutes with `rit`](../quick-start/).
