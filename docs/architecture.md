# Architecture

The system has three runtime pieces:

- WebSocket handler for authenticated handshakes
- hub for tenant/channel registration and fan-out
- HTTP inspection endpoints for health and active room counts

The room key is derived from `tenant_id` and `channel` so the hub can enforce isolation with a single map.
