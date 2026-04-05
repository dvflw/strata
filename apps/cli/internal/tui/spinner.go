package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

type spinnerModel struct {
	spinner spinner.Model
	action  func() (string, error)
	result  string
	err     error
	done    bool
}

type doneMsg struct {
	result string
	err    error
}

func (m spinnerModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		func() tea.Msg {
			result, err := m.action()
			return doneMsg{result: result, err: err}
		},
	)
}

func (m spinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case doneMsg:
		m.done = true
		m.result = msg.result
		m.err = msg.err
		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m spinnerModel) View() string {
	if m.done {
		if m.err != nil {
			return Error(fmt.Sprintf("error: %s", m.err))
		}
		return Success(m.result)
	}
	return fmt.Sprintf("%s working...", m.spinner.View())
}

func RunSpinner(label string, action func() (string, error)) error {
	sp := spinner.New()
	sp.Style = DimStyle

	model := spinnerModel{
		spinner: sp,
		action:  action,
	}

	prog := tea.NewProgram(model)
	final, err := prog.Run()
	if err != nil {
		return err
	}

	finished, ok := final.(spinnerModel)
	if ok && finished.err != nil {
		return finished.err
	}

	_ = label
	return nil
}
