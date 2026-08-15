package core

import (
	"context"
	"strings"

	"example.com/acl/internal/resourcepath"
)

type Request struct {
	Rule     string `json:"rule"`
	Resource string `json:"resource"`
}
type Response struct {
	Allowed bool `json:"allowed"`
}
type Service struct{}

func New() *Service { return &Service{} }
func (s *Service) Run(ctx context.Context, r Request) (Response, error) {
	if err := ctx.Err(); err != nil {
		return Response{}, err
	}
	resource, err := resourcepath.Decode(r.Resource)
	if err != nil {
		return Response{}, err
	}
	return Response{Allowed: matchesRule(r.Rule, resource)}, nil
}

func matchesRule(rule, resource string) bool {
	if !strings.HasSuffix(rule, "*") {
		return rule == resource
	}

	prefix := strings.TrimSuffix(rule, "*")
	if prefix == "" {
		return true
	}
	if strings.HasSuffix(prefix, "/") {
		return strings.HasPrefix(resource, prefix)
	}
	return resource == prefix || strings.HasPrefix(resource, prefix+"/")
}
