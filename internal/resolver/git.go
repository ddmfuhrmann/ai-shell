package resolver

import (
	"context"
	"os/exec"
	"strings"
)

type GitBranchResolver struct{}

func (r *GitBranchResolver) Matches(p string) bool { return strings.Contains(p, "branch") }
func (r *GitBranchResolver) IsAvailable() bool {
	_, err := exec.LookPath("git")
	return err == nil
}
func (r *GitBranchResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "git", "branch", "--format=%(refname:short)").Output()
	if err != nil {
		return nil, err
	}
	return stringsToOptions(splitLines(string(out))), nil
}

type GitRemoteResolver struct{}

func (r *GitRemoteResolver) Matches(p string) bool { return strings.Contains(p, "remote") }
func (r *GitRemoteResolver) IsAvailable() bool {
	_, err := exec.LookPath("git")
	return err == nil
}
func (r *GitRemoteResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "git", "remote").Output()
	if err != nil {
		return nil, err
	}
	return stringsToOptions(splitLines(string(out))), nil
}

func stringsToOptions(ss []string) []Option {
	opts := make([]Option, len(ss))
	for i, s := range ss {
		opts[i] = Option{Value: s}
	}
	return opts
}
