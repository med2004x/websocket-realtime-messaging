# System Design

## Room Model

Each room is identified as `tenant_id:channel`. Connections can only publish within their current room.

## Auth Model

The handshake requires a shared token in the query string. Invalid tokens are rejected before the socket upgrade completes.

## Runtime State

The hub keeps:

- active connections per room
- room counts for HTTP inspection
- cleanup on disconnect
