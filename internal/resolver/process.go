package resolver

import (
	"context"
	"os/exec"
	"strings"
)

type ProcessResolver struct{}

func (r *ProcessResolver) Matches(p string) bool {
	return strings.Contains(p, "process") || strings.Contains(p, "pid") || p == "proc"
}

func (r *ProcessResolver) IsAvailable() bool {
	_, err := exec.LookPath("ps")
	return err == nil
}

func (r *ProcessResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "ps", "-eo", "comm").Output()
	if err != nil {
		return nil, err
	}
	lines := splitLines(string(out))
	if len(lines) > 0 {
		lines = lines[1:] // skip header
	}
	return stringsToOptions(lines), nil
}
