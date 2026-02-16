# Alerting Service (Go)

This repository contains a minimal Alerting microservice in Go.

Features
- REST endpoints:
  - `POST /rules` — create rule
  - `POST /alerts/trigger` — trigger an alert for a rule
  - `GET /alerts` — list alerts
- gRPC service (proto included): `TriggerAlert`, `ListAlerts`, `AcknowledgeAlert`.

Quick start

1. Install protoc and the Go plugins:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

2. Generate Go protobuf code:

```bash
cd $(repo root)
protoc --go_out=. --go-grpc_out=. proto/alerting.proto
```

3a. Run REST only (no gRPC build tag needed):

```bash
go run ./cmd/server
```

3b. gRPC server runs by default (after you generate the protobuf Go files).

```bash
# generate pb (see step 2), then run the service (both REST + gRPC start):
go run ./cmd/server
```

Ports
- REST: `:8080`
- gRPC: `:50051` (available after protobuf code is generated)
