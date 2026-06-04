package ws

import (
	"encoding/json"
	"sync"
)

type Outgoing struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]bool // userID -> set of clients
}

func NewHub() *Hub {
	return &Hub{clients: map[string]map[*Client]bool{}}
}

func (h *Hub) Add(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c.UserID] == nil {
		h.clients[c.UserID] = map[*Client]bool{}
	}
	h.clients[c.UserID][c] = true
}

func (h *Hub) Remove(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	// stop writer goroutine
	c.Close()
	if set := h.clients[c.UserID]; set != nil {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, c.UserID)
		}
	}
}

func (h *Hub) IsOnline(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[userID]
	return ok
}

func (h *Hub) BroadcastJSON(v any) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	b, _ := json.Marshal(v)
	for _, set := range h.clients {
		for c := range set {
			c.SendRaw(b)
		}
	}
}

func (h *Hub) SendToUser(userID string, v any) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	set := h.clients[userID]
	if set == nil {
		return
	}
	b, _ := json.Marshal(v)
	for c := range set {
		c.SendRaw(b)
	}
}
