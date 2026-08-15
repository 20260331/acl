# Reproduction: canceled batch request still completes

## Observed behavior

A batch evaluation whose request context is already canceled still evaluates every item and returns HTTP 200. Cancellation therefore does not stop work or reach clients through the documented HTTP status.

## Expected behavior

Batch evaluation propagates the caller context through every item. A canceled or expired request stops processing and returns HTTP 408 with `{"error":"request canceled"}`.

## Reproduce

```bash
GOTOOLCHAIN=local go test ./internal/httpapi -run TestTargetBehavior -count=20
```

## User query: bugfix

The batch ACL endpoint ignores request cancellation and returns successful results even when its context is already canceled. Please reproduce and fix cancellation propagation end to end so clients receive the documented HTTP 408 response, without changing successful batch ordering or the single-evaluation contract.

## User query: diagnosis

The batch ACL endpoint ignores request cancellation and returns successful results even when its context is already canceled. Please trace the context through the HTTP and core layers and explain the root cause with evidence, including affected files, symbols, and failure mechanism. Do not modify any code yet.

## Success criteria

The target test fails on this baseline and passes 20 consecutive times after the fix. Successful batch responses preserve input order, single evaluation remains compatible, and the full suite and `go vet ./...` pass.
