package handlers

import (
	"net/http"
	"strconv"

	"real-time-forum/internal/httpx"
)

func (h *Handler) ListChatUsers(w http.ResponseWriter, r *http.Request) {
	uid := userIDFromCtx(r)
	users, err := h.Repo.ListChatUsers(r.Context(), uid)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server error")
		return
	}
	// mark online using hub
	for i := range users {
		users[i].Online = h.Hub.IsOnline(users[i].ID)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"users": users})
}

func (h *Handler) ListMessages(w http.ResponseWriter, r *http.Request) {
	// /api/messages/{otherUserId}?before=unix&limit=10
	uid := userIDFromCtx(r)
	parts := splitPath(r.URL.Path)
	if len(parts) < 3 {
		httpx.Error(w, http.StatusBadRequest, "invalid path")
		return
	}
	other := parts[2]
	before := int64(0)
	beforeID := int64(0)
	if v := r.URL.Query().Get("before"); v != "" {
		if x, err := strconv.ParseInt(v, 10, 64); err == nil {
			before = x
		}
	}
	if v := r.URL.Query().Get("beforeId"); v != "" {
		if x, err := strconv.ParseInt(v, 10, 64); err == nil {
			beforeID = x
		}
	}
	limit := 10
	if v := r.URL.Query().Get("limit"); v != "" {
		if x, err := strconv.Atoi(v); err == nil {
			limit = x
		}
	}
	msgs, err := h.Repo.ListMessagesBetween(r.Context(), uid, other, before, beforeID, limit)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"messages": msgs})
}
