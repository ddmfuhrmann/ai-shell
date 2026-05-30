package llm

import "context"

type Candidate struct {
	Command     string
	Description string
}

type ShellContext struct {
	OS    string
	Shell string
	CWD   string
	Files []string // top-level files in CWD, for project context
}

type Provider interface {
	Name() string
	Suggest(ctx context.Context, query string, sc ShellContext) ([]Candidate, error)
	// SuggestResolver returns a read-only shell command that lists valid values
	// for the given placeholder within the context of fullCommand.
	SuggestResolver(ctx context.Context, placeholder, fullCommand string) (string, error)
	// ExtractValues parses raw command output and returns only the relevant
	// values for the given placeholder, one per line.
	ExtractValues(ctx context.Context, placeholder, rawOutput string) ([]string, error)
}
