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
	// Clear fields so the next acquirer cannot inherit values from an earlier
	// request. sync.Pool reuses objects, and json.Decoder.Decode only writes
	// the fields present in the incoming body, leaving absent fields untouched.
	*request = core.Request{}
	evaluateRequestPool.Put(request)
}
