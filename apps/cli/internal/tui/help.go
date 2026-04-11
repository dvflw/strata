package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// HelpSection is one group of commands in the help output (e.g. "Auth", "Projects").
type HelpSection struct {
	Heading  string
	Commands []HelpCommand
}

// HelpCommand is a single command line: Name shown in bold, Desc dimmed.
type HelpCommand struct {
	Name string
	Desc string
}

// RenderHelp returns a styled help string for the CLI.
func RenderHelp(name, tagline, usage string, sections []HelpSection) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(PrimaryHex)).
		Bold(true)
	taglineStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))
	usageStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Italic(true)
	sectionStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(PrimaryHex)).
		Bold(true)
	commandStyle := lipgloss.NewStyle().
		Bold(true)
	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("245"))

	var b strings.Builder

	b.WriteString("\n")
	b.WriteString("  " + titleStyle.Render(name))
	b.WriteString("  " + taglineStyle.Render(tagline))
	b.WriteString("\n\n")
	b.WriteString("  " + usageStyle.Render(usage))
	b.WriteString("\n\n")

	for _, section := range sections {
		b.WriteString("  " + sectionStyle.Render(section.Heading))
		b.WriteString("\n")

		maxName := 0
		for _, cmd := range section.Commands {
			if len(cmd.Name) > maxName {
				maxName = len(cmd.Name)
			}
		}

		for _, cmd := range section.Commands {
			padding := strings.Repeat(" ", maxName-len(cmd.Name)+3)
			b.WriteString("    ")
			b.WriteString(commandStyle.Render(cmd.Name))
			b.WriteString(padding)
			b.WriteString(descStyle.Render(cmd.Desc))
			b.WriteString("\n")
		}

		b.WriteString("\n")
	}

	return b.String()
}
