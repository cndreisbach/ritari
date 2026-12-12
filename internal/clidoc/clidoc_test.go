package clidoc_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cndreisbach/ritari/internal/cli"
	"github.com/cndreisbach/ritari/internal/clidoc"
)

func render(t *testing.T) string {
	t.Helper()
	parser, err := cli.NewParser(&cli.CLI{}, io.Discard, io.Discard)
	require.NoError(t, err)
	var out bytes.Buffer
	require.NoError(t, clidoc.Render(&out, parser.Model.Node))
	return out.String()
}

func TestRender(t *testing.T) {
	doc := render(t)

	require.True(t, strings.HasPrefix(doc, "---\ntitle: Command reference\n"),
		"the page must start with Starlight frontmatter")
	require.Contains(t, doc, "## Global flags")
	require.Contains(t, doc, "`-o, --output=text\\|yaml\\|json`")
	require.Contains(t, doc, "## `rit note write`")
	require.Contains(t, doc, "### `rit note edit`")
	require.Contains(t, doc, "### `rit project init`")
	require.Contains(t, doc, "--expect-hash")
	require.Contains(t, doc, "rit note read <ref>")
	require.Contains(t, doc, "rit daily [<date>] [flags]")
	require.Contains(t, doc, "rit note write --title=STRING [flags]")
}

func TestRenderSkipsHiddenCommands(t *testing.T) {
	doc := render(t)
	require.NotContains(t, doc, "Old spelling of install skills")
	require.NotContains(t, doc, "rit skills")
}

func TestRenderPositionals(t *testing.T) {
	doc := render(t)
	require.Contains(t, doc, "| `<ref>` |")
	require.Contains(t, doc, "| `[<date>]` |")
}
