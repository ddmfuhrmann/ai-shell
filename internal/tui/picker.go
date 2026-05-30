package tui

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

type Item struct {
	title string
	desc  string
}

func NewItem(title, desc string) Item { return Item{title: title, desc: desc} }

func (i Item) Title() string       { return i.title }
func (i Item) Description() string { return i.desc }
func (i Item) FilterValue() string { return i.title }

type itemDelegate struct{}

func (d itemDelegate) Height() int                             { return 2 }
func (d itemDelegate) Spacing() int                            { return 0 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(Item)
	if !ok {
		return
	}
	if index == m.Index() {
		fmt.Fprint(w, selectedTitleStyle.Render("▸ "+i.title)+"\n")
		fmt.Fprint(w, selectedDescStyle.Render("  "+i.desc))
	} else {
		fmt.Fprint(w, normalTitleStyle.Render("  "+i.title)+"\n")
		fmt.Fprint(w, normalDescStyle.Render("  "+i.desc))
	}
}

type pickerModel struct {
	list     list.Model
	selected *Item
	quitting bool
}

func (m pickerModel) Init() tea.Cmd { return nil }

func (m pickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.quitting = true
			return m, tea.Quit
		case "enter":
			if i, ok := m.list.SelectedItem().(Item); ok {
				m.selected = &i
			}
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m pickerModel) View() string {
	if m.quitting {
		return ""
	}
	return "\n" + m.list.View()
}

// Pick shows a TUI list and returns the selected item title, or "" if aborted.
func Pick(title string, items []Item) (string, error) {
	listItems := make([]list.Item, len(items))
	for i, it := range items {
		listItems[i] = it
	}

	l := list.New(listItems, itemDelegate{}, 80, min(len(items)*3+4, 24))
	l.Title = title
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.Styles.Title = titleStyle
	l.Styles.PaginationStyle = paginationStyle

	m := pickerModel{list: l}
	p := tea.NewProgram(m, tea.WithOutput(errWriter()))
	result, err := p.Run()
	if err != nil {
		return "", err
	}

	final := result.(pickerModel)
	if final.quitting || final.selected == nil {
		return "", nil
	}
	return final.selected.title, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
