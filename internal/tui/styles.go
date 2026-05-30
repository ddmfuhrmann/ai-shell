package tui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
)

// renderer uses stderr so lipgloss detects color support correctly
// even when stdout is captured by the shell wrapper $().
var renderer = lipgloss.NewRenderer(os.Stderr)

var (
	purple = lipgloss.Color("135")
	pink   = lipgloss.Color("205")
	gray   = lipgloss.Color("240")
	white  = lipgloss.Color("255")

	promptStyle = renderer.NewStyle().Foreground(pink).Bold(true)

	titleStyle = renderer.NewStyle().
			MarginLeft(1).
			Padding(0, 1).
			Bold(true).
			Foreground(white).
			Background(purple)

	selectedTitleStyle = renderer.NewStyle().
				PaddingLeft(2).
				Bold(true).
				Foreground(pink)

	selectedDescStyle = renderer.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color("170"))

	normalTitleStyle = renderer.NewStyle().
				PaddingLeft(4).
				Foreground(white)

	normalDescStyle = renderer.NewStyle().
			PaddingLeft(4).
			Foreground(gray)

	paginationStyle = renderer.NewStyle().PaddingLeft(4).Foreground(gray)

	cmdStyle     = renderer.NewStyle().Foreground(lipgloss.Color("39")).Bold(true).PaddingLeft(2)
	confirmStyle = renderer.NewStyle().Foreground(gray)
	yesStyle     = renderer.NewStyle().Foreground(lipgloss.Color("82")).Bold(true)
	noStyle      = renderer.NewStyle().Foreground(lipgloss.Color("196"))

	spinnerStyle = renderer.NewStyle().Foreground(purple)
	spinnerText  = renderer.NewStyle().Foreground(white)
	spinnerDim   = renderer.NewStyle().Foreground(gray)
)
