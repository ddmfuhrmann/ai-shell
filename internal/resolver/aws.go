package resolver

import (
	"context"
	"os/exec"
	"strings"
)

type AWSBucketResolver struct{}

func (r *AWSBucketResolver) Matches(p string) bool {
	return p == "bucket" || p == "bucket_name" || strings.Contains(p, "s3")
}
func (r *AWSBucketResolver) IsAvailable() bool {
	_, err := exec.LookPath("aws")
	return err == nil
}
func (r *AWSBucketResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "aws", "s3", "ls",
		"--output", "text").Output()
	if err != nil {
		return nil, err
	}
	var opts []Option
	for _, line := range splitLines(string(out)) {
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}
		name := parts[2]
		date := parts[0]
		opts = append(opts, Option{Value: name, Label: name + "  —  created " + date})
	}
	return opts, nil
}

type AWSProfileResolver struct{}

func (r *AWSProfileResolver) Matches(p string) bool {
	return p == "profile" || p == "aws_profile"
}
func (r *AWSProfileResolver) IsAvailable() bool {
	_, err := exec.LookPath("aws")
	return err == nil
}
func (r *AWSProfileResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "aws", "configure", "list-profiles").Output()
	if err != nil {
		return nil, err
	}
	return stringsToOptions(splitLines(string(out))), nil
}

type AWSInstanceResolver struct{}

func (r *AWSInstanceResolver) Matches(p string) bool {
	return p == "instance" || p == "instance_id" || strings.Contains(p, "ec2")
}
func (r *AWSInstanceResolver) IsAvailable() bool {
	_, err := exec.LookPath("aws")
	return err == nil
}
func (r *AWSInstanceResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "aws", "ec2", "describe-instances",
		"--query", "Reservations[].Instances[].[InstanceId,Tags[?Key=='Name'].Value|[0],State.Name]",
		"--output", "text").Output()
	if err != nil {
		return nil, err
	}
	var opts []Option
	for _, line := range splitLines(string(out)) {
		parts := strings.Fields(line)
		if len(parts) < 1 {
			continue
		}
		id := parts[0]
		label := id
		if len(parts) >= 3 {
			label = id + "  —  " + parts[1] + "  [" + parts[2] + "]"
		} else if len(parts) == 2 {
			label = id + "  [" + parts[1] + "]"
		}
		opts = append(opts, Option{Value: id, Label: label})
	}
	return opts, nil
}

type AWSStackResolver struct{}

func (r *AWSStackResolver) Matches(p string) bool {
	return p == "stack" || p == "stack_name" || strings.Contains(p, "cloudformation")
}
func (r *AWSStackResolver) IsAvailable() bool {
	_, err := exec.LookPath("aws")
	return err == nil
}
func (r *AWSStackResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "aws", "cloudformation", "list-stacks",
		"--stack-status-filter", "CREATE_COMPLETE", "UPDATE_COMPLETE", "ROLLBACK_COMPLETE",
		"--query", "StackSummaries[].[StackName,StackStatus]",
		"--output", "text").Output()
	if err != nil {
		return nil, err
	}
	var opts []Option
	for _, line := range splitLines(string(out)) {
		parts := strings.Fields(line)
		if len(parts) < 1 {
			continue
		}
		name := parts[0]
		label := name
		if len(parts) == 2 {
			label = name + "  [" + parts[1] + "]"
		}
		opts = append(opts, Option{Value: name, Label: label})
	}
	return opts, nil
}

type AWSFunctionResolver struct{}

func (r *AWSFunctionResolver) Matches(p string) bool {
	return p == "function" || p == "function_name" || strings.Contains(p, "lambda")
}
func (r *AWSFunctionResolver) IsAvailable() bool {
	_, err := exec.LookPath("aws")
	return err == nil
}
func (r *AWSFunctionResolver) Resolve(ctx context.Context) ([]Option, error) {
	out, err := exec.CommandContext(ctx, "aws", "lambda", "list-functions",
		"--query", "Functions[].[FunctionName,Runtime,LastModified]",
		"--output", "text").Output()
	if err != nil {
		return nil, err
	}
	var opts []Option
	for _, line := range splitLines(string(out)) {
		parts := strings.Fields(line)
		if len(parts) < 1 {
			continue
		}
		name := parts[0]
		label := name
		if len(parts) >= 2 {
			label = name + "  —  " + parts[1]
		}
		opts = append(opts, Option{Value: name, Label: label})
	}
	return opts, nil
}
