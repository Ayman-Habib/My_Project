package router

import (
	"net/http"
	"strings"

	"real-time-forum/internal/handlers"
	"real-time-forum/internal/httpx"
)

func New(h *handlers.Handler) http.Handler {
	mux := http.NewServeMux()

	// static + SPA
	fs := http.FileServer(http.Dir("web"))
	mux.Handle("/", fs)

	// API
	mux.HandleFunc("/api/categories", h.RequireAuth(h.Categories))
	mux.HandleFunc("/api/me", h.Me)
	mux.HandleFunc("/api/register", h.Register)
	mux.HandleFunc("/api/login", h.Login)
	mux.HandleFunc("/api/logout", h.Logout)

	mux.HandleFunc("/api/posts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.RequireAuth(h.ListPosts)(w, r)
			return
		}
		if r.Method == http.MethodPost {
			h.RequireAuth(h.CreatePost)(w, r)
			return
		}
		httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	mux.HandleFunc("/api/posts/", func(w http.ResponseWriter, r *http.Request) {
		// /api/posts/{id} or /api/posts/{id}/comments
		if strings.HasSuffix(r.URL.Path, "/comments") {
			if r.Method == http.MethodGet {
				h.RequireAuth(h.ListComments)(w, r)
				return
			}
			if r.Method == http.MethodPost {
				h.RequireAuth(h.CreateComment)(w, r)
				return
			}
			httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if r.Method == http.MethodGet {
			h.RequireAuth(h.GetPost)(w, r)
			return
		}
		httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	mux.HandleFunc("/api/chat/users", h.RequireAuth(h.ListChatUsers))
	mux.HandleFunc("/api/messages/", h.RequireAuth(h.ListMessages))

	// WebSocket
	mux.HandleFunc("/ws", h.WS)

	return mux
}
