# Reproduction: one authorization request changes another decision

## Observed behavior

Two distinct rule/resource pairs can interfere when evaluated by the same long-running service. After the first pair is allowed, a second pair that should be denied receives the earlier allowed result. Restarting the service or reversing the request order changes the symptom.

## Expected behavior

Each decision must be isolated by the complete rule and resource values. Repeated identical requests may be cached, but different inputs must never share a decision.

## Reproduce

```bash
GOTOOLCHAIN=local go test ./internal/httpapi -run TestTargetBehavior -count=20
```

## User query: bugfix

In a long-running ACL process, one allowed evaluation can make a later, different rule/resource pair return `allowed=true`. The result depends on request history and disappears after restart. Please reproduce and fix the isolation failure without disabling caching, weakening tests, or changing the JSON contract.

## User query: diagnosis

In a long-running ACL process, one allowed evaluation can make a later, different rule/resource pair return `allowed=true`. The result depends on request history and disappears after restart. Please investigate and explain the root cause with concrete evidence, including the affected files, symbols, and failure mechanism. Do not modify any code yet.

## Success criteria

The target test fails on this baseline, passes after the fix for 20 consecutive runs, and identical requests still produce stable decisions. The full suite, race detector, and `go vet ./...` must pass.
