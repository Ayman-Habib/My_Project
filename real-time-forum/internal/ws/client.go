package ws

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Client struct {
	Conn   *websocket.Conn
	UserID string

	mu        sync.Mutex
	send      chan []byte
	closeOnce sync.Once
}

func NewClient(conn *websocket.Conn, userID string) *Client {
	return &Client{
		Conn:   conn,
		UserID: userID,
		send:   make(chan []byte, 256),
	}
}

func (c *Client) Close() {
	c.closeOnce.Do(func() {
		close(c.send)
	})
}

func (c *Client) SendRaw(b []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case c.send <- b:
	default:
		// drop if buffer full
	}
}

func (c *Client) WritePump() {
	defer c.Conn.Close()
	for msg := range c.send {
		_ = c.Conn.WriteMessage(websocket.TextMessage, msg)
	}
}
