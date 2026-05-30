package shell

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

type Executor interface {
	Execute(cmd string) error
}

// PrintExecutor writes the command to stdout — used with shell wrapper `eval $(ai ...)`.
type PrintExecutor struct{}

func (e *PrintExecutor) Execute(cmd string) error {
	fmt.Println(cmd)
	return nil
}

// ExecExecutor replaces the current process with the command via syscall.Exec.
// Only suitable for commands that don't need to modify shell state.
type ExecExecutor struct{}

func (e *ExecExecutor) Execute(cmd string) error {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	return syscall.Exec(shell, []string{shell, "-c", cmd}, os.Environ())
}

// ClipboardExecutor copies the command to the system clipboard.
type ClipboardExecutor struct{}

func (e *ClipboardExecutor) Execute(cmd string) error {
	var clipCmd *exec.Cmd
	switch {
	case commandExists("pbcopy"):
		clipCmd = exec.Command("pbcopy")
	case commandExists("xclip"):
		clipCmd = exec.Command("xclip", "-selection", "clipboard")
	case commandExists("wl-copy"):
		clipCmd = exec.Command("wl-copy")
	default:
		return fmt.Errorf("no clipboard tool found (pbcopy/xclip/wl-copy)")
	}

	clipCmd.Stdin = stringReader(cmd)
	if err := clipCmd.Run(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "copied to clipboard: %s\n", cmd)
	return nil
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

type stringReader string

func (s stringReader) Read(p []byte) (int, error) {
	n := copy(p, []byte(s))
	return n, nil
}

func New(mode string) Executor {
	switch mode {
	case "exec":
		return &ExecExecutor{}
	case "clipboard":
		return &ClipboardExecutor{}
	default:
		return &PrintExecutor{}
	}
}

// InitSnippet returns the shell function to add to the user's shell rc file.
func InitSnippet(shellName string) string {
	switch shellName {
	case "fish":
		return `# Add to ~/.config/fish/config.fish
function ai
    set cmd (command ai $argv)
    if test -n "$cmd"
        commandline $cmd
    end
end`
	case "bash":
		return `# Add to ~/.bashrc
ai() {
  cmd=$(command ai "$@")
  if [ -n "$cmd" ]; then
    READLINE_LINE="$cmd"
    READLINE_POINT=${#cmd}
  fi
}`
	default: // zsh
		return `# Add to ~/.zshrc
_ai_impl() {
  case "$1" in
    init|config|help|completion|-h|--help)
      command ai "$@"
      ;;
    *)
      cmd=$(command ai "$@")
      [ -n "$cmd" ] && print -z "$cmd"
      ;;
  esac
}
alias ai='noglob _ai_impl'`
	}
}
