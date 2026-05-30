package resolver

import (
	"context"
	"os/exec"
	"strings"
)

type GCloudProjectResolver struct{}

func (r *GCloudProjectResolver) Matches(p string) bool {
	return p == "project" || p == "project_id" || strings.Contains(p, "gcp_project")
}
func (r *GCloudProjectResolver) IsAvailable() bool {
	_, err := exec.LookPath("gcloud")
	return err == nil
}
func (r *GCloudProjectResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "gcloud", "projects", "list",
		"--format=value(projectId,name)").Output()
	if err != nil {
		return nil, err
	}
	var opts []Option
	for _, line := range splitLines(string(out)) {
		parts := strings.SplitN(line, "\t", 2)
		id := parts[0]
		label := id
		if len(parts) == 2 {
			label = id + "  —  " + parts[1]
		}
		opts = append(opts, Option{Value: id, Label: label})
	}
	return opts, nil
}

type GCloudRegionResolver struct{}

func (r *GCloudRegionResolver) Matches(p string) bool {
	return p == "region" || p == "zone" || strings.Contains(p, "region")
}
func (r *GCloudRegionResolver) IsAvailable() bool {
	_, err := exec.LookPath("gcloud")
	return err == nil
}
func (r *GCloudRegionResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "gcloud", "compute", "regions", "list",
		"--format=value(name,status)").Output()
	if err != nil {
		return nil, err
	}
	var opts []Option
	for _, line := range splitLines(string(out)) {
		parts := strings.SplitN(line, "\t", 2)
		name := parts[0]
		label := name
		if len(parts) == 2 {
			label = name + "  [" + parts[1] + "]"
		}
		opts = append(opts, Option{Value: name, Label: label})
	}
	return opts, nil
}

type GCloudClusterResolver struct{}

func (r *GCloudClusterResolver) Matches(p string) bool {
	return p == "cluster" || p == "cluster_name" || strings.Contains(p, "gke")
}
func (r *GCloudClusterResolver) IsAvailable() bool {
	_, err := exec.LookPath("gcloud")
	return err == nil
}
func (r *GCloudClusterResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "gcloud", "container", "clusters", "list",
		"--format=value(name,location,status)").Output()
	if err != nil {
		return nil, err
	}
	var opts []Option
	for _, line := range splitLines(string(out)) {
		parts := strings.SplitN(line, "\t", 3)
		name := parts[0]
		label := name
		if len(parts) == 3 {
			label = name + "  —  " + parts[1] + "  [" + parts[2] + "]"
		}
		opts = append(opts, Option{Value: name, Label: label})
	}
	return opts, nil
}

type GCloudFunctionResolver struct{}

func (r *GCloudFunctionResolver) Matches(p string) bool {
	return p == "function" || p == "function_name" || strings.Contains(p, "cloud_function")
}
func (r *GCloudFunctionResolver) IsAvailable() bool {
	_, err := exec.LookPath("gcloud")
	return err == nil
}
func (r *GCloudFunctionResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "gcloud", "functions", "list",
		"--format=value(name,status,region)").Output()
	if err != nil {
		return nil, err
	}
	var opts []Option
	for _, line := range splitLines(string(out)) {
		parts := strings.SplitN(line, "\t", 3)
		name := parts[0]
		// gcloud returns full resource path, extract just the function name
		if idx := strings.LastIndex(name, "/"); idx >= 0 {
			name = name[idx+1:]
		}
		label := name
		if len(parts) == 3 {
			label = name + "  —  " + parts[2] + "  [" + parts[1] + "]"
		}
		opts = append(opts, Option{Value: name, Label: label})
	}
	return opts, nil
}

type GCloudBucketResolver struct{}

func (r *GCloudBucketResolver) Matches(p string) bool {
	return p == "bucket" || p == "bucket_name" || strings.Contains(p, "gcs")
}
func (r *GCloudBucketResolver) IsAvailable() bool {
	_, err := exec.LookPath("gsutil")
	return err == nil
}
func (r *GCloudBucketResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "gsutil", "ls").Output()
	if err != nil {
		return nil, err
	}
	var opts []Option
	for _, line := range splitLines(string(out)) {
		name := strings.TrimPrefix(strings.TrimSuffix(line, "/"), "gs://")
		opts = append(opts, Option{Value: name, Label: line})
	}
	return opts, nil
}
