package httpapi

import (
	"sync"

	"example.com/acl/internal/core"
)

var evaluateRequestPool = sync.Pool{
	New: func() any { return new(core.Request) },
}

func acquireRequest() *core.Request {
	return evaluateRequestPool.Get().(*core.Request)
}

func releaseRequest(request *core.Request) {
	*request = core.Request{}
	evaluateRequestPool.Put(request)
}
