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
		// Evaluate every matching rule rather than the first one, so that a
		// matching deny overrides matching allows regardless of array order.
		// When no rule matches, access is denied by default.
		allow, deny := false, false
		for _, rule := range r.Rules {
			if !matchesRule(rule.Pattern, r.Resource) {
				continue
			}
			switch rule.Effect {
			case "allow":
				allow = true
			case "deny":
				deny = true
			}
		}
		return Response{Allowed: allow && !deny}, nil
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
