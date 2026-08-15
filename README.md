# Resource authorization service

acl is a standalone Go service with an HTTP API and an in-memory domain engine.

## Authorization rules

- Exact rules match one resource, for example `reports/daily`.
- A trailing `*` matches a resource segment and its descendants. For example, `admin*` matches `admin` and `admin/users`, but not `administrator`.
- A trailing `/*` matches descendants only. For example, `admin/*` matches `admin/users`, but not `admin`.
- `*` matches every resource.

## API

`POST /v1/evaluate` accepts:

```json
{"rule":"admin*","resource":"admin/users"}
```

and returns:

```json
{"allowed":true}
```

`GET /healthz` reports service health.

`POST /v1/evaluate/batch` accepts a `requests` array and returns ordered `results`. Cancellation of either single or batch evaluations is propagated and reported as HTTP 408.

## Run

```bash
export GOTOOLCHAIN=local
go run ./cmd/acl
```

The server listens on port `8080`.

## Test

```bash
export GOTOOLCHAIN=local
go build ./...
go test ./... -count=1
go vet ./...
```
