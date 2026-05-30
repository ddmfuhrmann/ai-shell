package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type inputModel struct {
	input    textinput.Model
	prompt   string
	value    string
	quitting bool
}

func (m inputModel) Init() tea.Cmd { return textinput.Blink }

func (m inputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		case "enter":
			m.value = m.input.Value()
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m inputModel) View() string {
	if m.quitting {
		return ""
	}
	return fmt.Sprintf("\n%s\n%s\n", promptStyle.Render(m.prompt), m.input.View())
}

// Input prompts the user for a free-text value. Returns "" if aborted.
func Input(prompt string) (string, error) {
	ti := textinput.New()
	ti.Placeholder = "type a value..."
	ti.Focus()
	ti.Width = 60

	m := inputModel{input: ti, prompt: prompt}
	p := tea.NewProgram(m, tea.WithOutput(errWriter()))
	result, err := p.Run()
	if err != nil {
		return "", err
	}

	final := result.(inputModel)
	if final.quitting {
		return "", nil
	}
	return final.value, nil
}
