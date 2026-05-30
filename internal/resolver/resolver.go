package resolver

import (
	"context"
	"strings"
)

// Option is a selectable value with an optional human-readable label.
type Option struct {
	Value string // substituted into the command
	Label string // shown in the picker (defaults to Value if empty)
}

func (o Option) Display() string {
	if o.Label != "" {
		return o.Label
	}
	return o.Value
}

type Resolver interface {
	Matches(placeholder string) bool
	IsAvailable() bool
	Resolve(ctx context.Context) ([]Option, error)
}

type Registry struct {
	resolvers []Resolver
}

func NewRegistry() *Registry {
	r := &Registry{}
	r.Register(
		&DockerContainerResolver{},
		&DockerImageResolver{},
		&GitBranchResolver{},
		&GitRemoteResolver{},
		&KubePodResolver{},
		&KubeNamespaceResolver{},
		&KubeContextResolver{},
		&ProcessResolver{},
		// gcloud
		&GCloudProjectResolver{},
		&GCloudRegionResolver{},
		&GCloudClusterResolver{},
		&GCloudFunctionResolver{},
		&GCloudBucketResolver{},
		// aws
		&AWSBucketResolver{},
		&AWSProfileResolver{},
		&AWSInstanceResolver{},
		&AWSStackResolver{},
		&AWSFunctionResolver{},
	)
	return r
}

func (r *Registry) Register(rs ...Resolver) {
	r.resolvers = append(r.resolvers, rs...)
}

func (r *Registry) Find(placeholder string) Resolver {
	lower := strings.ToLower(placeholder)
	for _, res := range r.resolvers {
		if res.Matches(lower) && res.IsAvailable() {
			return res
		}
	}
	return nil
}
