package core

import (
	"context"
	"strings"
)

type Request struct {
	Rule     string `json:"rule"`
	Rules    []Rule `json:"rules,omitempty"`
	Resource string `json:"resource"`
}
type Rule struct {
	Pattern string `json:"pattern"`
	Effect  string `json:"effect"`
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
	if len(r.Rules) > 0 {
		for _, rule := range r.Rules {
			if matchesRule(rule.Pattern, r.Resource) {
				return Response{Allowed: rule.Effect == "allow"}, nil
			}
		}
		return Response{}, nil
	}
	return Response{Allowed: matchesRule(r.Rule, r.Resource)}, nil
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
