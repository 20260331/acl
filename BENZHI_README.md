# acl - Evaluation Guide

This repository is a healthy baseline for isolated Go coding tasks.

## Toolchain

- Container image: `golang:1.26.5-bookworm`
- Module language: Go 1.26
- `GOTOOLCHAIN=local`

## Standard commands

```bash
go build ./...
go run ./cmd/acl
go test ./... -count=1
go vet ./...
```

## Docker

```bash
./build_benzhi_docker.sh acl-amd64 linux/amd64
./build_benzhi_docker.sh acl-arm64 linux/arm64
```

Start an interactive evaluation container with:

```bash
docker run -it acl-amd64:latest
```
