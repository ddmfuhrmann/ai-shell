package pipeline

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"

	"os/exec"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ddmfuhrmann/ai-shell/internal/config"
	"github.com/ddmfuhrmann/ai-shell/internal/llm"
	"github.com/ddmfuhrmann/ai-shell/internal/resolver"
	"github.com/ddmfuhrmann/ai-shell/internal/shell"
	"github.com/ddmfuhrmann/ai-shell/internal/tui"
)

var placeholderRe = regexp.MustCompile(`<([a-zA-Z_][a-zA-Z0-9_-]*)>`)

func Run(ctx context.Context, query string, cfg *config.Config, dryRun bool) error {
	provider, err := llm.NewProvider(cfg)
	if err != nil {
		return err
	}

	sc := llm.ShellContext{
		OS:    runtime.GOOS,
		Shell: os.Getenv("SHELL"),
		CWD:   cwd(),
		Files: cwdFiles(),
	}

	// Show spinner while calling LLM
	candidates, err := withSpinner(ctx, fmt.Sprintf("Asking %s...", provider.Name()), func() ([]llm.Candidate, error) {
		return provider.Suggest(ctx, query, sc)
	})
	if err != nil {
		return fmt.Errorf("LLM error: %w", err)
	}
	if len(candidates) == 0 {
		return fmt.Errorf("no commands suggested")
	}

	// Pick a command
	items := make([]tui.Item, len(candidates))
	for i, c := range candidates {
		items[i] = tui.NewItem(c.Command, c.Description)
	}
	selected, err := tui.Pick("Select a command", items)
	if err != nil {
		return err
	}
	if selected == "" {
		return fmt.Errorf("aborted")
	}

	// Resolve placeholders
	cmd, err := resolvePlaceholders(ctx, selected, provider)
	if err != nil {
		return err
	}

	// Confirm
	if cfg.Shell.ConfirmAlways && !dryRun {
		ok, err := tui.Confirm(cmd)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("aborted")
		}
	}

	// Execute
	var executor shell.Executor
	if dryRun {
		executor = &shell.PrintExecutor{}
	} else {
		executor = shell.New(cfg.Shell.ExecutionMode)
	}
	return executor.Execute(cmd)
}

func resolvePlaceholders(ctx context.Context, cmd string, provider llm.Provider) (string, error) {
	reg := resolver.NewRegistry()
	matches := placeholderRe.FindAllStringSubmatch(cmd, -1)
	seen := map[string]bool{}

	for _, m := range matches {
		placeholder := m[0] // e.g. <container>
		name := m[1]        // e.g. container

		if seen[placeholder] {
			continue
		}
		seen[placeholder] = true

		value, err := resolveOne(ctx, reg, provider, name, placeholder, cmd)
		if err != nil {
			return "", err
		}
		cmd = strings.ReplaceAll(cmd, placeholder, shellEscape(value))
	}

	return cmd, nil
}

func resolveOne(ctx context.Context, reg *resolver.Registry, provider llm.Provider, name, placeholder, fullCmd string) (string, error) {
	// 1. try known registry resolvers first
	res := reg.Find(name)
	if res != nil {
		options, err := res.Resolve(ctx)
		if err == nil && len(options) > 0 {
			return pickOption(fmt.Sprintf("Select %s", name), options)
		}
	}

	// 2. ask LLM for a resolution command, show it to user for confirmation
	suggested, err := provider.SuggestResolver(ctx, placeholder, fullCmd)
	if err == nil && suggested != "" {
		fmt.Fprintf(os.Stderr, "\n")
		ok, err := tui.Confirm(fmt.Sprintf("run to list options for %s: %s", placeholder, suggested))
		if err != nil {
			return "", err
		}
		if ok {
			out, err := runSafeCommand(ctx, suggested)
			if err == nil && len(out) > 0 {
				clean, err := provider.ExtractValues(ctx, placeholder, strings.Join(out, "\n"))
				if err != nil || len(clean) == 0 {
					clean = out
				}
				return pickFromList(fmt.Sprintf("Select %s", name), clean)
			}
		}
	}

	// 3. fallback: manual input
	typed, err := tui.Input(fmt.Sprintf("Enter value for %s:", placeholder))
	if err != nil {
		return "", err
	}
	if typed == "" {
		return "", fmt.Errorf("aborted")
	}
	return typed, nil
}

// pickOption shows a picker where the label is rich but the returned value is Option.Value.
func pickOption(title string, options []resolver.Option) (string, error) {
	items := make([]tui.Item, len(options))
	for i, o := range options {
		items[i] = tui.NewItem(o.Display(), "")
	}
	picked, err := tui.Pick(title, items)
	if err != nil || picked == "" {
		if picked == "" {
			return "", fmt.Errorf("aborted")
		}
		return "", err
	}
	// map display label back to value
	for _, o := range options {
		if o.Display() == picked {
			return o.Value, nil
		}
	}
	return picked, nil
}

func pickFromList(title string, options []string) (string, error) {
	items := make([]tui.Item, len(options))
	for i, o := range options {
		items[i] = tui.NewItem(o, "")
	}
	picked, err := tui.Pick(title, items)
	if err != nil {
		return "", err
	}
	if picked == "" {
		return "", fmt.Errorf("aborted")
	}
	return picked, nil
}

// runSafeCommand executes a shell command and returns its output lines.
// Only commands starting with known safe prefixes are allowed.
func runSafeCommand(ctx context.Context, cmd string) ([]string, error) {
	safePrefixes := []string{
		"docker ", "kubectl ", "git ", "ls ", "find ", "ps ", "lsof ",
		"cat ", "echo ", "printenv", "env", "which ", "brew ",
	}
	safe := false
	for _, prefix := range safePrefixes {
		if strings.HasPrefix(cmd, prefix) {
			safe = true
			break
		}
	}
	if !safe {
		return nil, fmt.Errorf("command not in safe list: %s", cmd)
	}

	out, err := exec.CommandContext(ctx, "sh", "-c", cmd).Output()
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

func shellEscape(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func cwd() string {
	dir, _ := os.Getwd()
	return dir
}

func cwdFiles() []string {
	entries, err := os.ReadDir(".")
	if err != nil {
		return nil
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			files = append(files, e.Name())
		}
	}
	// cap at 40 to avoid bloating the prompt
	if len(files) > 40 {
		files = files[:40]
	}
	return files
}

// --- spinner helper ---

type spinnerModel struct {
	spinner  spinner.Model
	message  string
	done     bool
	result   []llm.Candidate
	err      error
	fetchFn  func() ([]llm.Candidate, error)
}

type doneMsg struct {
	result []llm.Candidate
	err    error
}

func (m spinnerModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		r, err := m.fetchFn()
		return doneMsg{result: r, err: err}
	})
}

func (m spinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case doneMsg:
		m.result = msg.result
		m.err = msg.err
		m.done = true
		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			m.err = fmt.Errorf("aborted")
			m.done = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m spinnerModel) View() string {
	if m.done {
		return ""
	}
	return fmt.Sprintf("\n  %s %s %s\n",
		m.spinner.View(),
		spinnerText.Render(m.message),
		spinnerDim.Render("ctrl+c to cancel"),
	)
}

var (
	lipglossRenderer = lipgloss.NewRenderer(os.Stderr)
	spinnerStyle     = lipglossRenderer.NewStyle().Foreground(lipgloss.Color("135"))
	spinnerText      = lipglossRenderer.NewStyle().Foreground(lipgloss.Color("255"))
	spinnerDim       = lipglossRenderer.NewStyle().Foreground(lipgloss.Color("240"))
)

func withSpinner(_ context.Context, message string, fn func() ([]llm.Candidate, error)) ([]llm.Candidate, error) {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = spinnerStyle

	m := spinnerModel{spinner: s, message: message, fetchFn: fn}
	p := tea.NewProgram(m, tea.WithOutput(os.Stderr))
	result, err := p.Run()
	if err != nil {
		return nil, err
	}
	final := result.(spinnerModel)
	return final.result, final.err
}
