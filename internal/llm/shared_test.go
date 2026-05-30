package llm

import (
	"testing"
)

func TestParseCandidates_valid(t *testing.T) {
	raw := `[{"command":"docker ps","description":"List containers"},{"command":"docker ps -a","description":"List all containers"}]`
	candidates, err := parseCandidates(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(candidates))
	}
	if candidates[0].Command != "docker ps" {
		t.Errorf("unexpected command: %s", candidates[0].Command)
	}
}

func TestParseCandidates_withMarkdownFences(t *testing.T) {
	raw := "```json\n[{\"command\":\"ls -la\",\"description\":\"List files\"}]\n```"
	candidates, err := parseCandidates(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 1 || candidates[0].Command != "ls -la" {
		t.Errorf("unexpected result: %+v", candidates)
	}
}

func TestParseCandidates_unescapedQuotes(t *testing.T) {
	// LLM returns unescaped double quotes inside command strings
	raw := `[{"command":"docker images --filter "dangling=true"","description":"List dangling images"}]`
	candidates, err := parseCandidates(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) == 0 {
		t.Fatal("expected at least one candidate from regex fallback")
	}
}

func TestParseCandidates_empty(t *testing.T) {
	_, err := parseCandidates("[]")
	if err != nil {
		t.Fatal(err)
	}
}

func TestExtractWithRegex(t *testing.T) {
	raw := `[
  {"command":"kubectl get pods","description":"List pods"},
  {"command":"kubectl describe pod <pod>","description":"Describe a pod"}
]`
	candidates, err := extractWithRegex(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 2 {
		t.Fatalf("expected 2, got %d", len(candidates))
	}
	if candidates[1].Command != "kubectl describe pod <pod>" {
		t.Errorf("unexpected command: %s", candidates[1].Command)
	}
}
