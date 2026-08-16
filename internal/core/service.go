package core

import (
	"context"
	"strings"
	"sync"
)

type Request struct {
	Rule     string `json:"rule"`
	Resource string `json:"resource"`
}
type Response struct {
	Allowed bool `json:"allowed"`
}
type Service struct {
	mu    sync.RWMutex
	cache map[decisionCacheKey]Response
}

func New() *Service { return &Service{cache: make(map[decisionCacheKey]Response)} }
func (s *Service) Run(ctx context.Context, r Request) (Response, error) {
	if err := ctx.Err(); err != nil {
		return Response{}, err
	}
	key := decisionCacheKey{rule: r.Rule, resource: r.Resource}
	s.mu.RLock()
	response, ok := s.cache[key]
	s.mu.RUnlock()
	if ok {
		return response, nil
	}

	response = Response{Allowed: matchesRule(r.Rule, r.Resource)}
	s.mu.Lock()
	s.cache[key] = response
	s.mu.Unlock()
	return response, nil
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
