# Reproduction: omitted rule inherits an earlier authorization

## Observed behavior

After a complete request authorizes `admin/users`, a later request containing only the same `resource` can also return `allowed=true`. The incomplete request should not be evaluated at all, and the symptom depends on earlier traffic handled by the process.

## Expected behavior

Every evaluation is decoded into independent state. Both `rule` and `resource` are required; an omitted field produces `400 {"error":"invalid request"}`.

## Reproduce

```bash
GOTOOLCHAIN=local go test ./internal/httpapi -run TestTargetBehavior -count=20
```

## User query: bugfix

After one valid ACL request is allowed, a later JSON body that omits `rule` can inherit that authorization instead of returning HTTP 400. Please reproduce and fix the cross-request state leak while preserving request pooling, the existing JSON contract, and strict unknown-field handling.

## User query: diagnosis

After one valid ACL request is allowed, a later JSON body that omits `rule` can inherit that authorization instead of returning HTTP 400. Please investigate the state transition across requests and explain the root cause with evidence, including affected files, symbols, and mechanism. Do not modify any code yet.

## Success criteria

The target test fails on this baseline and passes 20 consecutive times after the fix. Complete requests, malformed JSON handling, the race detector, the full suite, and `go vet ./...` must continue to pass.
