package handlers

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"real-time-forum/internal/httpx"
	"real-time-forum/internal/ws"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// same-origin SPA; allow localhost dev
		return true
	},
}

type wsIn struct {
	Type string `json:"type"`
	Data struct {
		To      string `json:"to"`
		Content string `json:"content"`
	} `json:"data"`
}

func (h *Handler) WS(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userIDFromRequest(r)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := ws.NewClient(conn, uid)
	h.Hub.Add(client)

	// broadcast presence
	h.Hub.BroadcastJSON(ws.Outgoing{Type: "presence", Data: map[string]any{"userId": uid, "online": true}})

	// writer
	go client.WritePump()

	// reader loop
	defer func() {
		h.Hub.Remove(client)
		_ = conn.Close()
		// broadcast offline if no more clients for that user
		if !h.Hub.IsOnline(uid) {
			h.Hub.BroadcastJSON(ws.Outgoing{Type: "presence", Data: map[string]any{"userId": uid, "online": false}})
		}
	}()

	for {
		var in wsIn
		if err := conn.ReadJSON(&in); err != nil {
			return
		}
		switch in.Type {
		case "pm":
			to := in.Data.To
			content := in.Data.Content
			if to == "" || content == "" {
				continue
			}
			msg, err := h.Repo.CreateMessage(r.Context(), uid, to, content)
			if err != nil {
				continue
			}
			payload := ws.Outgoing{Type: "pm", Data: msg}
			// Send to BOTH receiver and sender so both UIs update in real time.
			// The front-end appends messages when it receives the "pm" event.
			// If we only push to the receiver, the sender won't see their own
			// message until a refresh.
			h.Hub.SendToUser(to, payload)
			h.Hub.SendToUser(uid, payload)
			// notify sidebar reorder for both users
			h.Hub.SendToUser(to, ws.Outgoing{Type: "pm_new", Data: map[string]any{"fromId": uid, "at": msg.CreatedAt}})
			h.Hub.SendToUser(uid, ws.Outgoing{Type: "pm_new", Data: map[string]any{"fromId": to, "at": msg.CreatedAt}})
		case "ping":
			_ = conn.WriteJSON(ws.Outgoing{Type: "pong", Data: map[string]any{"at": time.Now().Unix()}})
		}
	}
}
