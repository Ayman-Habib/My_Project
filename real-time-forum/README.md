# real-time-forum (mandatory)

Single-page forum + private messages using Go, SQLite, and WebSockets.

## Features (mandatory)
- Registration / Login / Logout (cookie session)
- Posts with categories + comments
- Private messages in real time (WebSocket)
- Online/offline list always visible, ordered by last message (Discord-like)
- Chat history pagination: loads 10 at a time; scrolling up loads 10 more (throttled)

## Requirements
- Go 1.22+
- SQLite

## Run
```bash
go mod tidy
go run ./cmd/server
```

Open:
- http://localhost:8080

## Notes
- Frontend is **plain HTML/CSS/JS**, no frameworks.
- Only **one HTML file**: `web/index.html`
