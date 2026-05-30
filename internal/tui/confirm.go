package tui

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func errWriter() *os.File { return os.Stderr }

type confirmModel struct {
	cmd      string
	result   bool
	answered bool
}

func (m confirmModel) Init() tea.Cmd { return nil }

func (m confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "y", "Y", "enter":
			m.result = true
			m.answered = true
			return m, tea.Quit
		case "n", "N", "ctrl+c", "esc", "q":
			m.result = false
			m.answered = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m confirmModel) View() string {
	if m.answered {
		return ""
	}
	hint := yesStyle.Render("[y] yes") + "  " + noStyle.Render("[n] no")
	return fmt.Sprintf("\n%s\n%s\n%s\n",
		promptStyle.Render("run to resolve placeholder:"),
		cmdStyle.Render("$ "+m.cmd),
		confirmStyle.Render("  ")+hint,
	)
}

// Confirm shows a command and asks for y/n. Returns false if aborted.
func Confirm(cmd string) (bool, error) {
	m := confirmModel{cmd: cmd}
	p := tea.NewProgram(m, tea.WithOutput(os.Stderr))
	result, err := p.Run()
	if err != nil {
		return false, err
	}
	return result.(confirmModel).result, nil
}
