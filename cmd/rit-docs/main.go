// Command rit-docs writes the CLI command reference as markdown, for the
// website's command reference page.
package main

import (
	"os"

	"github.com/cndreisbach/ritari/internal/cli"
	"github.com/cndreisbach/ritari/internal/clidoc"
)

func main() {
	parser, err := cli.NewParser(&cli.CLI{}, os.Stdout, os.Stderr)
	if err != nil {
		os.Exit(2)
	}
	if err := clidoc.Render(os.Stdout, parser.Model.Node); err != nil {
		os.Exit(1)
	}
}
