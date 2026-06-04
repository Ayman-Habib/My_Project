package handlers

import (
	"net/http"
	"strings"

	"real-time-forum/internal/httpx"
)

var allowedCategories = []string{"General", "Tech", "Gaming", "News", "Help"}

func (h *Handler) Categories(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"categories": allowedCategories})
}

func (h *Handler) ListPosts(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	posts, err := h.Repo.ListPostsByCategory(r.Context(), category, 100)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"posts": posts})
}

func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	uid := userIDFromCtx(r)
	var body struct {
		Title    string `json:"title"`
		Content  string `json:"content"`
		Category string `json:"category"`
	}
	if err := httpx.ReadJSON(r, &body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	if !isAllowedCategory(body.Category) {
		httpx.Error(w, http.StatusBadRequest, "invalid category")
		return
	}
	p, err := h.Repo.CreatePost(r.Context(), uid, body.Title, body.Content, body.Category)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"post": p})
}

func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r.URL.Path)
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	p, err := h.Repo.GetPost(r.Context(), id)
	if err != nil {
		notFoundOr500(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"post": p})
}

func (h *Handler) ListComments(w http.ResponseWriter, r *http.Request) {
	// /api/posts/{id}/comments
	parts := splitPath(r.URL.Path)
	if len(parts) < 4 {
		httpx.Error(w, http.StatusBadRequest, "invalid path")
		return
	}
	// parts: api posts {id} comments
	id64, ok := parseID("/" + parts[2])
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	cs, err := h.Repo.ListComments(r.Context(), id64, 500)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"comments": cs})
}

func (h *Handler) CreateComment(w http.ResponseWriter, r *http.Request) {
	uid := userIDFromCtx(r)
	parts := splitPath(r.URL.Path)
	if len(parts) < 4 {
		httpx.Error(w, http.StatusBadRequest, "invalid path")
		return
	}
	id64, ok := parseID("/" + parts[2])
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var body struct {
		Content string `json:"content"`
	}
	if err := httpx.ReadJSON(r, &body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	c, err := h.Repo.CreateComment(r.Context(), uid, id64, body.Content)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"comment": c})
}

func isAllowedCategory(cat string) bool {
	cat = strings.TrimSpace(cat)
	for _, c := range allowedCategories {
		if c == cat {
			return true
		}
	}
	return false
}
