package tui

import (
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

type interactiveTableModel struct {
	table      table.Model
	copyColumn int
	copyLabel  string
	message    string
	quit       bool
}

func (m interactiveTableModel) Init() tea.Cmd { return nil }

func (m interactiveTableModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "q", "ctrl+c", "esc":
			m.quit = true
			return m, tea.Quit
		case "enter", "c", "y":
			row := m.table.SelectedRow()
			if m.copyColumn < len(row) {
				val := row[m.copyColumn]
				termenv.DefaultOutput().Copy(val)
				m.message = "Copied " + val
			}
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m interactiveTableModel) View() string {
	status := DimStyle.Render("↑/↓ navigate • enter/c copies " + m.copyLabel + " • q to quit")
	if m.message != "" {
		status = SuccessStyle.Render("✓ " + m.message)
	}
	return m.table.View() + "\n" + status + "\n"
}

// RunInteractiveTable shows a navigable table where pressing enter/c/y copies
// the value at copyColumn on the current row to the clipboard via OSC 52.
//
// copyLabel is used in the help hint ("enter/c copies <copyLabel>").
func RunInteractiveTable(columns []table.Column, rows []table.Row, copyColumn int, copyLabel string) error {
	height := len(rows) + 2
	if height < 4 {
		height = 4
	}
	if height > 20 {
		height = 20
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(height),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		Foreground(lipgloss.Color(PrimaryHex)).
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		BorderForeground(lipgloss.Color("240")).
		Bold(true)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("0")).
		Background(lipgloss.Color(PrimaryHex)).
		Bold(false)
	t.SetStyles(s)

	m := interactiveTableModel{table: t, copyColumn: copyColumn, copyLabel: copyLabel}
	prog := tea.NewProgram(m)
	_, err := prog.Run()
	return err
}
