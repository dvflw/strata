package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type PickerItem struct {
	Label string
	Value string
}

type pickerModel struct {
	title    string
	items    []PickerItem
	cursor   int
	selected *PickerItem
	quit     bool
}

func (m pickerModel) Init() tea.Cmd {
	return nil
}

func (m pickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "enter":
			chosen := m.items[m.cursor]
			m.selected = &chosen
			return m, tea.Quit
		case "q", "ctrl+c":
			m.quit = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m pickerModel) View() string {
	out := HeaderStyle.Render(m.title) + "\n\n"
	for idx, item := range m.items {
		cursor := "  "
		if idx == m.cursor {
			cursor = "> "
		}
		line := fmt.Sprintf("%s%s", cursor, item.Label)
		if idx == m.cursor {
			out += BoldStyle.Render(line) + "\n"
		} else {
			out += line + "\n"
		}
	}
	out += "\n" + DimStyle.Render("↑/↓ to navigate, enter to select, q to quit")
	return out
}

func RunPicker(title string, items []PickerItem) (*PickerItem, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("no items to pick from")
	}

	model := pickerModel{
		title: title,
		items: items,
	}

	prog := tea.NewProgram(model)
	final, err := prog.Run()
	if err != nil {
		return nil, err
	}

	finished, ok := final.(pickerModel)
	if !ok || finished.quit {
		return nil, fmt.Errorf("cancelled")
	}
	if finished.selected == nil {
		return nil, fmt.Errorf("nothing selected")
	}
	return finished.selected, nil
}
