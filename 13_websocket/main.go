package main

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// ============================================
// WEBSOCKET UPGRADER
// ============================================

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins (configure in production!)
	},
}

// ============================================
// CLIENT
// ============================================

type Client struct {
	ID       string
	Conn     *websocket.Conn
	Send     chan []byte
	Hub      *Hub
	Username string
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Broadcast message to all clients
		msg := Message{
			Type:      "message",
			Content:   string(message),
			Username:  c.Username,
			Timestamp: time.Now().Format(time.RFC3339),
		}
		c.Hub.Broadcast <- msg
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// ============================================
// MESSAGE
// ============================================

type Message struct {
	Type      string `json:"type"`
	Content   string `json:"content"`
	Username  string `json:"username"`
	Timestamp string `json:"timestamp"`
}

// ============================================
// HUB (Manages all clients)
// ============================================

type Hub struct {
	Clients    map[*Client]bool
	Broadcast  chan Message
	Register   chan *Client
	Unregister chan *Client
	mutex      sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[*Client]bool),
		Broadcast:  make(chan Message),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mutex.Lock()
			h.Clients[client] = true
			h.mutex.Unlock()

			// Notify others
			msg := Message{
				Type:      "user_joined",
				Content:   client.Username + " joined the chat",
				Username:  "System",
				Timestamp: time.Now().Format(time.RFC3339),
			}
			h.broadcastMessage(msg)
			log.Printf("Client connected: %s (%s)", client.Username, client.ID)

		case client := <-h.Unregister:
			h.mutex.Lock()
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.Send)
			}
			h.mutex.Unlock()

			// Notify others
			msg := Message{
				Type:      "user_left",
				Content:   client.Username + " left the chat",
				Username:  "System",
				Timestamp: time.Now().Format(time.RFC3339),
			}
			h.broadcastMessage(msg)
			log.Printf("Client disconnected: %s", client.Username)

		case message := <-h.Broadcast:
			h.broadcastMessage(message)
		}
	}
}

func (h *Hub) broadcastMessage(msg Message) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	msgBytes, _ := json.Marshal(msg)
	for client := range h.Clients {
		select {
		case client.Send <- msgBytes:
		default:
			close(client.Send)
			delete(h.Clients, client)
		}
	}
}

func (h *Hub) GetOnlineUsers() []string {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	users := make([]string, 0, len(h.Clients))
	for client := range h.Clients {
		users = append(users, client.Username)
	}
	return users
}

// ============================================
// HANDLERS
// ============================================

import "encoding/json"

func serveWs(hub *Hub, c *gin.Context) {
	username := c.Query("username")
	if username == "" {
		username = "Anonymous"
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &Client{
		ID:       generateID(),
		Conn:     conn,
		Send:     make(chan []byte, 256),
		Hub:      hub,
		Username: username,
	}

	hub.Register <- client

	go client.WritePump()
	go client.ReadPump()
}

func generateID() string {
	return time.Now().Format("20060102150405.000000")
}

// ============================================
// MAIN
// ============================================

func main() {
	hub := NewHub()
	go hub.Run()

	r := gin.Default()

	// Serve static HTML for testing
	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, htmlPage)
	})

	// WebSocket endpoint
	r.GET("/ws", func(c *gin.Context) {
		serveWs(hub, c)
	})

	// REST API - Get online users
	r.GET("/api/users", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"users": hub.GetOnlineUsers(),
			"count": len(hub.Clients),
		})
	})

	log.Println("🚀 WebSocket server running on http://localhost:8080")
	log.Println("📡 WebSocket endpoint: ws://localhost:8080/ws?username=YourName")
	r.Run(":8080")
}

// ============================================
// HTML TEST PAGE
// ============================================

const htmlPage = `
<!DOCTYPE html>
<html>
<head>
    <title>Go WebSocket Chat</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        #messages { border: 1px solid #ccc; height: 400px; overflow-y: scroll; padding: 10px; margin-bottom: 10px; }
        .message { margin: 5px 0; padding: 5px; background: #f5f5f5; border-radius: 4px; }
        .system { background: #e3f2fd; color: #1565c0; }
        input[type="text"] { width: 70%; padding: 10px; }
        button { padding: 10px 20px; background: #4CAF50; color: white; border: none; cursor: pointer; }
        button:hover { background: #45a049; }
        #status { padding: 10px; margin-bottom: 10px; border-radius: 4px; }
        .connected { background: #c8e6c9; color: #2e7d32; }
        .disconnected { background: #ffcdd2; color: #c62828; }
    </style>
</head>
<body>
    <h1>🚀 Go WebSocket Chat</h1>

    <div id="login">
        <input type="text" id="username" placeholder="Enter your name">
        <button onclick="connect()">Connect</button>
    </div>

    <div id="chat" style="display: none;">
        <div id="status" class="disconnected">Disconnected</div>
        <div id="messages"></div>
        <input type="text" id="messageInput" placeholder="Type a message..." onkeypress="if(event.key==='Enter')sendMessage()">
        <button onclick="sendMessage()">Send</button>
    </div>

    <script>
        let ws;

        function connect() {
            const username = document.getElementById('username').value || 'Anonymous';
            ws = new WebSocket('ws://localhost:8080/ws?username=' + encodeURIComponent(username));

            ws.onopen = function() {
                document.getElementById('login').style.display = 'none';
                document.getElementById('chat').style.display = 'block';
                document.getElementById('status').className = 'connected';
                document.getElementById('status').textContent = 'Connected as ' + username;
            };

            ws.onmessage = function(event) {
                const msg = JSON.parse(event.data);
                const div = document.createElement('div');
                div.className = 'message' + (msg.type !== 'message' ? ' system' : '');
                div.innerHTML = '<strong>' + msg.username + ':</strong> ' + msg.content +
                               ' <small>(' + new Date(msg.timestamp).toLocaleTimeString() + ')</small>';
                document.getElementById('messages').appendChild(div);
                document.getElementById('messages').scrollTop = document.getElementById('messages').scrollHeight;
            };

            ws.onclose = function() {
                document.getElementById('status').className = 'disconnected';
                document.getElementById('status').textContent = 'Disconnected';
            };
        }

        function sendMessage() {
            const input = document.getElementById('messageInput');
            if (input.value && ws) {
                ws.send(input.value);
                input.value = '';
            }
        }
    </script>
</body>
</html>
`
