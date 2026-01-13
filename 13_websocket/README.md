# WebSocket Real-time Chat

## Run

```bash
cd 13_websocket
go mod tidy
go run main.go
```

Open http://localhost:8080 in your browser to test the chat.

## Features

- Real-time chat with WebSocket
- Multiple clients support
- User join/leave notifications
- Online users list
- Ping/Pong heartbeat

## WebSocket Flow

```
Browser                    Server
   │                          │
   │  GET /ws?username=John   │
   │  Upgrade: websocket      │
   ├─────────────────────────>│
   │                          │
   │  101 Switching Protocols │
   │<─────────────────────────┤
   │                          │
   │  ══════ CONNECTED ══════ │
   │                          │
   │  Send: "Hello!"          │
   ├─────────────────────────>│
   │                          │  Broadcast to all
   │  Receive: {message}      │
   │<─────────────────────────┤
   │                          │
   │  Ping                    │
   │<─────────────────────────┤
   │  Pong                    │
   ├─────────────────────────>│
   │                          │
   │  Close                   │
   ├─────────────────────────>│
   │                          │
```

## Architecture

```
Hub (Central Manager)
 │
 ├── Clients map
 │    ├── Client 1 (Conn, Send channel)
 │    ├── Client 2 (Conn, Send channel)
 │    └── Client N (Conn, Send channel)
 │
 ├── Register channel
 ├── Unregister channel
 └── Broadcast channel
```

## Key Concepts

| Component | Description |
|-----------|-------------|
| `Upgrader` | HTTP → WebSocket upgrade |
| `Hub` | Manages all client connections |
| `Client` | Single WebSocket connection |
| `ReadPump` | Goroutine reading from client |
| `WritePump` | Goroutine writing to client |
| `Broadcast` | Send message to all clients |

## JavaScript Client

```javascript
const ws = new WebSocket('ws://localhost:8080/ws?username=John');

ws.onopen = () => console.log('Connected');
ws.onmessage = (e) => console.log('Message:', JSON.parse(e.data));
ws.onclose = () => console.log('Disconnected');

ws.send('Hello everyone!');
```
