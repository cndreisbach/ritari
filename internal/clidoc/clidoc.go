// Package clidoc renders the CLI command tree as a markdown reference page.
package clidoc

import (
	"fmt"
	"io"
	"strings"

	"github.com/alecthomas/kong"
)

const header = `---
title: Command reference
description: Every rit command and flag, generated from the command tree.
---

This page is generated from the ` + "`rit`" + ` command tree by ` + "`mise run docs:cli`" + `.
Do not edit it by hand: change the command tree and regenerate.

## Global flags

These apply to every command.

`

// Render writes the reference for the command tree rooted at root.
func Render(w io.Writer, root *kong.Node) error {
	globals := make(map[string]bool, len(root.Flags))
	for _, f := range root.Flags {
		globals[f.Name] = true
	}

	var b strings.Builder
	b.WriteString(header)
	writeFlagTable(&b, root.Flags)

	for _, child := range root.Children {
		writeCommand(&b, child, "rit", 2, globals)
	}

	_, err := io.WriteString(w, b.String())
	return err
}

// writeCommand appends one command section and its subcommands.
func writeCommand(b *strings.Builder, node *kong.Node, parent string, level int, globals map[string]bool) {
	if node.Hidden {
		return
	}
	path := parent + " " + node.Name
	fmt.Fprintf(b, "%s `%s`\n\n", strings.Repeat("#", min(level, 6)), path)

	if node.Help != "" {
		b.WriteString(node.Help)
		b.WriteString("\n\n")
	}

	fmt.Fprintf(b, "```text\n%s\n```\n\n", usage(path, node))

	if len(node.Positional) > 0 {
		b.WriteString("**Arguments**\n\n")
		b.WriteString("| Argument | Description |\n| --- | --- |\n")
		for _, p := range node.Positional {
			fmt.Fprintf(b, "| `%s` | %s |\n", escape(positionalName(p)), cell(p.Help))
		}
		b.WriteString("\n")
	}

	var own []*kong.Flag
	for _, f := range node.Flags {
		if !globals[f.Name] && !f.Hidden {
			own = append(own, f)
		}
	}
	if len(own) > 0 {
		b.WriteString("**Flags**\n\n")
		writeFlagTable(b, own)
	}

	for _, child := range node.Children {
		writeCommand(b, child, path, level+1, globals)
	}
}

// writeFlagTable appends a flag table, omitting hidden flags.
func writeFlagTable(b *strings.Builder, flags []*kong.Flag) {
	b.WriteString("| Flag | Description |\n| --- | --- |\n")
	for _, f := range flags {
		if f.Hidden {
			continue
		}
		fmt.Fprintf(b, "| `%s` | %s |\n", escape(flagName(f)), cell(flagHelp(f)))
	}
	b.WriteString("\n")
}

// usage renders one line of usage, as kong would print it.
func usage(path string, node *kong.Node) string {
	var parts []string
	parts = append(parts, path)
	if !node.Leaf() {
		parts = append(parts, "<command>")
	}
	for _, p := range node.Positional {
		parts = append(parts, positionalName(p))
	}
	for _, f := range node.Flags {
		if !f.Hidden && f.Required {
			parts = append(parts, "--"+f.Name+"="+f.FormatPlaceHolder())
		}
	}
	if len(node.Flags) > 0 {
		parts = append(parts, "[flags]")
	}
	return strings.Join(parts, " ")
}

// positionalName renders a positional as <name> or [<name>].
func positionalName(p *kong.Value) string {
	if p.Required {
		return "<" + p.Name + ">"
	}
	return "[<" + p.Name + ">]"
}

// flagName renders a flag with its shorthand and placeholder.
func flagName(f *kong.Flag) string {
	var name string
	if f.Short != 0 {
		name = fmt.Sprintf("-%c, --%s", f.Short, f.Name)
	} else {
		name = "--" + f.Name
	}
	if !f.IsBool() && !f.IsCounter() {
		name += "=" + f.FormatPlaceHolder()
	}
	return name
}

// flagHelp is the flag's help text, marking required flags.
func flagHelp(f *kong.Flag) string {
	help := f.Help
	if f.Required {
		if help == "" {
			return "Required."
		}
		help += " (required)"
	}
	return help
}

// cell makes text safe inside a markdown table cell.
func cell(s string) string {
	return escape(strings.ReplaceAll(strings.TrimSpace(s), "\n", " "))
}

// escape escapes pipes and collapses backticks that would end a code span.
func escape(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}
