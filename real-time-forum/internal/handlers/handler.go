package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/httpx"
	"real-time-forum/internal/repository"
	"real-time-forum/internal/ws"
)

type Handler struct {
	Repo *repository.Repo
	Hub  *ws.Hub
}

func (h *Handler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := h.userIDFromRequest(r)
		if !ok {
			httpx.Error(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		ctx := context.WithValue(r.Context(), ctxUserIDKey{}, uid)
		next(w, r.WithContext(ctx))
	}
}

type ctxUserIDKey struct{}

func userIDFromCtx(r *http.Request) string {
	v := r.Context().Value(ctxUserIDKey{})
	if v == nil {
		return ""
	}
	return v.(string)
}

func (h *Handler) userIDFromRequest(r *http.Request) (string, bool) {
	token, ok := auth.ReadSessionCookie(r)
	if !ok {
		return "", false
	}
	uid, err := h.Repo.GetUserIDBySession(r.Context(), token)
	if err != nil {
		return "", false
	}
	return uid, true
}

func parseID(path string) (int64, bool) {
	// expects .../{id}
	parts := splitPath(path)
	if len(parts) == 0 {
		return 0, false
	}
	id, err := strconv.ParseInt(parts[len(parts)-1], 10, 64)
	return id, err == nil
}

func splitPath(p string) []string {
	out := []string{}
	cur := ""
	for i := 0; i < len(p); i++ {
		if p[i] == '/' {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
			continue
		}
		cur += string(p[i])
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// helper: translate sql.ErrNoRows
func notFoundOr500(w http.ResponseWriter, err error) {
	if err == sql.ErrNoRows {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	httpx.Error(w, http.StatusInternalServerError, "server error")
}
