package resolver

import (
	"context"
	"os/exec"
	"strings"
)

type DockerContainerResolver struct{}

func (r *DockerContainerResolver) Matches(p string) bool {
	return strings.Contains(p, "container") || p == "name" ||
		p == "container_id" || p == "container_name" || p == "id"
}

func (r *DockerContainerResolver) IsAvailable() bool {
	_, err := exec.LookPath("docker")
	return err == nil
}

func (r *DockerContainerResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "docker", "ps", "-a",
		"--format", "{{.Names}}\t{{.Image}}\t{{.Status}}").Output()
	if err != nil {
		return nil, err
	}
	var options []Option
	for _, line := range splitLines(string(out)) {
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 1 {
			continue
		}
		name := parts[0]
		label := name
		if len(parts) == 3 {
			label = name + "  —  " + parts[1] + "  [" + parts[2] + "]"
		}
		options = append(options, Option{Value: name, Label: label})
	}
	return options, nil
}

type DockerImageResolver struct{}

func (r *DockerImageResolver) Matches(p string) bool {
	return strings.Contains(p, "image")
}

func (r *DockerImageResolver) IsAvailable() bool {
	_, err := exec.LookPath("docker")
	return err == nil
}

func (r *DockerImageResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "docker", "images",
		"--format", "{{.Repository}}:{{.Tag}}\t{{.Size}}\t{{.CreatedSince}}").Output()
	if err != nil {
		return nil, err
	}
	var options []Option
	for _, line := range splitLines(string(out)) {
		parts := strings.SplitN(line, "\t", 3)
		name := parts[0]
		label := name
		if len(parts) == 3 {
			label = name + "  —  " + parts[1] + "  " + parts[2]
		}
		options = append(options, Option{Value: name, Label: label})
	}
	return options, nil
}

func splitLines(s string) []string {
	var result []string
	for _, line := range strings.Split(strings.TrimSpace(s), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			result = append(result, line)
		}
	}
	return result
}
