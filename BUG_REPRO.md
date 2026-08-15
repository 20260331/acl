# Reproduction: deny precedence changes with rule order

## Observed behavior

When an allow rule for a broad resource tree appears before a narrower deny rule, the protected resource is authorized. Reversing the same two rules denies it.

## Expected behavior

Any matching deny rule must override matching allow rules, independent of input order. Existing single-rule requests and the JSON response shape must remain compatible.

## Reproduce

```bash
GOTOOLCHAIN=local go test ./internal/httpapi -run TestTargetBehavior -count=20
```

## User query: bugfix

Our ACL endpoint makes a policy decision depend on the order of the `rules` array. A broad allow followed by a narrower deny still authorizes payroll exports. Please reproduce the problem and fix it without weakening tests or changing the existing single-rule JSON contract.

## User query: diagnosis

Our ACL endpoint makes a policy decision depend on the order of the `rules` array. A broad allow followed by a narrower deny still authorizes payroll exports. Please investigate and explain the root cause with evidence, including the affected files, symbols, and failure mechanism. Do not modify any code yet.

## Success criteria

The target test fails on this baseline, passes after the fix for 20 consecutive runs, and the full test suite and `go vet ./...` pass.
