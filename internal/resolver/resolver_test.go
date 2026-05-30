package resolver

import (
	"testing"
)

func TestDockerContainerResolver_Matches(t *testing.T) {
	r := &DockerContainerResolver{}
	for _, p := range []string{"container", "container_id", "container_name", "id", "name"} {
		if !r.Matches(p) {
			t.Errorf("expected Matches(%q) = true", p)
		}
	}
	for _, p := range []string{"image", "branch", "pod"} {
		if r.Matches(p) {
			t.Errorf("expected Matches(%q) = false", p)
		}
	}
}

func TestGitBranchResolver_Matches(t *testing.T) {
	r := &GitBranchResolver{}
	for _, p := range []string{"branch", "git_branch", "target_branch"} {
		if !r.Matches(p) {
			t.Errorf("expected Matches(%q) = true", p)
		}
	}
}

func TestGCloudProjectResolver_Matches(t *testing.T) {
	r := &GCloudProjectResolver{}
	for _, p := range []string{"project", "project_id", "gcp_project_id"} {
		if !r.Matches(p) {
			t.Errorf("expected Matches(%q) = true", p)
		}
	}
}

func TestAWSFunctionResolver_Matches(t *testing.T) {
	r := &AWSFunctionResolver{}
	for _, p := range []string{"function", "function_name", "lambda_function"} {
		if !r.Matches(p) {
			t.Errorf("expected Matches(%q) = true", p)
		}
	}
}

func TestOptionDisplay(t *testing.T) {
	o := Option{Value: "my-container", Label: "my-container  —  postgres:16  [Running]"}
	if o.Display() != o.Label {
		t.Errorf("expected Display() to return Label when set")
	}

	o2 := Option{Value: "main"}
	if o2.Display() != "main" {
		t.Errorf("expected Display() to return Value when Label is empty")
	}
}
