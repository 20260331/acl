package httpapi

import "example.com/acl/internal/core"

type evaluateRequest struct {
	Rule     string      `json:"rule"`
	Rules    []core.Rule `json:"rules"`
	Resource string      `json:"resource"`
}

func (r evaluateRequest) coreRequest() core.Request {
	return core.Request{Rule: r.Rule, Rules: r.Rules, Resource: r.Resource}
}
