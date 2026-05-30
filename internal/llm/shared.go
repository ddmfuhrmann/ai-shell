package llm

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

func splitLines(s string) []string {
	var result []string
	for _, line := range strings.Split(strings.TrimSpace(s), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			result = append(result, line)
		}
	}
	return result
}

func extractValuesPrompt(placeholder, rawOutput string) string {
	return fmt.Sprintf(`From this command output, extract only the values that would be used as %s.
Return one value per line, no headers, no extra text, no explanation.
%s`, placeholder, rawOutput)
}

func resolverPrompt(placeholder, fullCommand string) string {
	return fmt.Sprintf(`I need to fill in %s in this shell command: %s
What single read-only shell command would list valid values for %s?
Reply with ONLY the shell command, nothing else. No explanation, no markdown.
The command must be safe to run (no writes, no deletes).`, placeholder, fullCommand, placeholder)
}

func cleanResolverOutput(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```bash")
	s = strings.TrimPrefix(s, "```sh")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}

func buildPrompt(query string, sc ShellContext) string {
	filesLine := ""
	if len(sc.Files) > 0 {
		filesLine = fmt.Sprintf("\nProject files: %s", strings.Join(sc.Files, ", "))
	}
	return fmt.Sprintf(`Generate 2-5 shell commands for: "%s"
OS: %s, Shell: %s, CWD: %s%s
Return ONLY a valid JSON array. Each object must have "command" (string) and "description" (string, one line).
Use <placeholder_name> for unknown values the user must supply (e.g. <container>, <branch>).
IMPORTANT: always use single quotes inside commands (never double quotes) to avoid breaking the JSON.
Example: [{"command":"docker logs --tail 100 <container>","description":"Stream last 100 log lines"}]`,
		query, sc.OS, sc.Shell, sc.CWD, filesLine)
}

var (
	cmdRe  = regexp.MustCompile(`"command"\s*:\s*"((?:[^"\\]|\\.)*)"`)
	descRe = regexp.MustCompile(`"description"\s*:\s*"((?:[^"\\]|\\.)*)"`)
)

func extractWithRegex(raw string) ([]Candidate, error) {
	cmds := cmdRe.FindAllStringSubmatch(raw, -1)
	descs := descRe.FindAllStringSubmatch(raw, -1)
	if len(cmds) == 0 {
		return nil, fmt.Errorf("could not extract commands from LLM response:\n%s", raw)
	}
	candidates := make([]Candidate, len(cmds))
	for i, m := range cmds {
		candidates[i].Command = m[1]
		if i < len(descs) {
			candidates[i].Description = descs[i][1]
		}
	}
	return candidates, nil
}

func parseCandidates(raw string) ([]Candidate, error) {
	raw = strings.TrimSpace(raw)
	if idx := strings.Index(raw, "["); idx >= 0 {
		raw = raw[idx:]
	}
	if idx := strings.LastIndex(raw, "]"); idx >= 0 {
		raw = raw[:idx+1]
	}

	var items []struct {
		Command     string `json:"command"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return extractWithRegex(raw)
	}

	candidates := make([]Candidate, 0, len(items))
	for _, it := range items {
		if it.Command != "" {
			candidates = append(candidates, Candidate{Command: it.Command, Description: it.Description})
		}
	}
	return candidates, nil
}
