package pipeline

import (
	"testing"
)

func TestShellEscape(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"simple", "'simple'"},
		{"with space", "'with space'"},
		{"it's", "'it'\\''s'"},
		{"", "''"},
		{"a'b'c", "'a'\\''b'\\''c'"},
	}
	for _, c := range cases {
		got := shellEscape(c.input)
		if got != c.expected {
			t.Errorf("shellEscape(%q) = %q, want %q", c.input, got, c.expected)
		}
	}
}

func TestPlaceholderRegex(t *testing.T) {
	cases := []struct {
		cmd      string
		expected []string
	}{
		{"docker logs <container>", []string{"<container>"}},
		{"kubectl scale deployment <name> --replicas=<count>", []string{"<name>", "<count>"}},
		{"git push <remote> <branch>", []string{"<remote>", "<branch>"}},
		{"ls -la", nil},
	}
	for _, c := range cases {
		matches := placeholderRe.FindAllString(c.cmd, -1)
		if len(matches) != len(c.expected) {
			t.Errorf("cmd=%q: got %v, want %v", c.cmd, matches, c.expected)
			continue
		}
		for i, m := range matches {
			if m != c.expected[i] {
				t.Errorf("cmd=%q match[%d]: got %q, want %q", c.cmd, i, m, c.expected[i])
			}
		}
	}
}
