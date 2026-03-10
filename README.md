# WebSocket Realtime Messaging

WebSocket Realtime Messaging provides a tenant-aware channel hub for low-latency fan-out messaging with an authenticated WebSocket handshake and HTTP inspection endpoints. It is built for teams that need one backend to isolate channels by tenant while still supporting lightweight operational introspection.

## Problem Statement
Realtime backends become fragile when tenant isolation is implicit, broadcast state is scattered, and authentication happens only after a socket is already accepted. This repository solves that by authenticating the handshake up front, routing connections through a tenant/channel hub, and exposing channel state through HTTP endpoints.

## Architecture
See [`docs/diagrams/architecture.mmd`](docs/diagrams/architecture.mmd).

## Key Design Decisions
- Tenant and channel keys are composed into one room identifier to avoid cross-tenant fan-out leaks.
- The WebSocket hub owns registration, fan-out, and disconnect cleanup instead of spreading that logic across handlers.
- Auth is validated during the handshake before a client joins any room.
- HTTP endpoints expose active channels and health so operators can inspect runtime state without attaching to sockets.
- The repo stays self-contained by keeping room state in memory while isolating the hub behind a clear interface.

## Tech Stack
- Go `1.25`
- `github.com/gorilla/websocket` `v1.5.3`
- `github.com/rs/zerolog` `v1.34.0`
- Docker Compose `v2`

## How It Works
Clients connect to `/ws?tenant_id=...&channel=...&token=...`. The server validates the shared token, registers the connection in the room for that tenant and channel, and relays JSON messages to every other client in the same room. HTTP endpoints expose current room counts and health for local operations.

## Scalability Model
The first bottleneck is in-memory room state per instance. Horizontal scaling is possible, but fan-out across multiple instances would require a shared pub/sub backbone such as Redis or NATS while preserving the same tenant/channel contract.

## Running Locally
```bash
go test ./...
docker compose up --build
```

## Configuration
- `APP_PORT`: HTTP and WebSocket port.
- `LOG_LEVEL`: zerolog level.
- `AUTH_TOKEN`: shared bearer used during the WebSocket handshake.

## API Reference or CLI Usage
Socket URL:

```text
ws://localhost:8077/ws?tenant_id=tenant-atlas&channel=ops&token=shared-demo-token
```

Inspect channel state:

```bash
curl http://localhost:8077/channels
```

## Tests
```bash
go test ./...
```

The suite covers room fan-out and handshake auth validation.

## License
MIT
