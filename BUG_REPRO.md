# Reproduction: double-encoded resource changes authorization

## Observed behavior

The HTTP API correctly authorizes the encoded resource `admin%2Fusers`, but it also authorizes `admin%252Fusers`. The latter should remain a literal percent-encoded segment after the transport performs its single decoding pass.

## Expected behavior

HTTP resource values are URL-decoded exactly once before authorization. Additional percent sequences exposed by that pass must not be decoded again by another layer.

## Reproduce

```bash
GOTOOLCHAIN=local go test ./internal/httpapi -run TestTargetBehavior -count=20
```

## User query: bugfix

Our ACL HTTP endpoint treats a double-encoded resource as if it were a normal child path and grants access. A single-encoded path must continue to work, but decoding must happen exactly once. Please reproduce and fix the issue without changing the response JSON or weakening tests.

## User query: diagnosis

Our ACL HTTP endpoint treats a double-encoded resource as if it were a normal child path and grants access, while a single-encoded path is expected to work. Please investigate and explain where the extra interpretation occurs, with evidence naming the affected files, symbols, and failure mechanism. Do not modify any code yet.

## Success criteria

The double-encoded target is denied for 20 consecutive runs after the fix, the single-encoded resource remains allowed, and the full suite and `go vet ./...` pass.
