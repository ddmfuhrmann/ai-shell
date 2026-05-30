package resolver

import (
	"context"
	"os/exec"
	"strings"
)

type KubePodResolver struct{}

func (r *KubePodResolver) Matches(p string) bool { return strings.Contains(p, "pod") }
func (r *KubePodResolver) IsAvailable() bool {
	_, err := exec.LookPath("kubectl")
	return err == nil
}
func (r *KubePodResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "kubectl", "get", "pods",
		"--no-headers", "-o", "custom-columns=NAME:.metadata.name,STATUS:.status.phase,READY:.status.containerStatuses[0].ready").Output()
	if err != nil {
		return nil, err
	}
	var options []Option
	for _, line := range splitLines(string(out)) {
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		name := parts[0]
		label := name
		if len(parts) >= 3 {
			label = name + "  —  " + parts[1] + "  ready:" + parts[2]
		}
		options = append(options, Option{Value: name, Label: label})
	}
	return options, nil
}

type KubeNamespaceResolver struct{}

func (r *KubeNamespaceResolver) Matches(p string) bool { return strings.Contains(p, "namespace") }
func (r *KubeNamespaceResolver) IsAvailable() bool {
	_, err := exec.LookPath("kubectl")
	return err == nil
}
func (r *KubeNamespaceResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "kubectl", "get", "namespaces", "-o", "name").Output()
	if err != nil {
		return nil, err
	}
	lines := splitLines(string(out))
	for i, l := range lines {
		lines[i] = strings.TrimPrefix(l, "namespace/")
	}
	return stringsToOptions(lines), nil
}

type KubeContextResolver struct{}

func (r *KubeContextResolver) Matches(p string) bool {
	return strings.Contains(p, "context") || strings.Contains(p, "cluster")
}
func (r *KubeContextResolver) IsAvailable() bool {
	_, err := exec.LookPath("kubectl")
	return err == nil
}
func (r *KubeContextResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "kubectl", "config", "get-contexts", "-o", "name").Output()
	if err != nil {
		return nil, err
	}
	return stringsToOptions(splitLines(string(out))), nil
}
