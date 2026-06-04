package handlers

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/httpx"
	"real-time-forum/internal/repository"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Nickname  string `json:"nickname"`
		Age       int    `json:"age"`
		Gender    string `json:"gender"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Email     string `json:"email"`
		Password  string `json:"password"`
	}
	if err := httpx.ReadJSON(r, &body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid json")
		return
	}


	if !emailRegex.MatchString(strings.TrimSpace(body.Email)) {
		httpx.Error(w, http.StatusBadRequest, "invalid email format")
		return
	}

	u, err := h.Repo.CreateUser(r.Context(), repository.CreateUserInput{
		Nickname:  body.Nickname,
		Age:       body.Age,
		Gender:    body.Gender,
		FirstName: body.FirstName,
		LastName:  body.LastName,
		Email:     body.Email,
		Password:  body.Password,
	})
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	// auto login after register
	token, err := auth.NewToken()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server error")
		return
	}
	exp := time.Now().Add(auth.SessionDuration)
	_ = h.Repo.CreateSession(r.Context(), token, u.ID, exp.Unix())
	auth.SetSessionCookie(w, token, exp)
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"user": u})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if err := httpx.ReadJSON(r, &body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid json")
		return
	}

	
	login := strings.TrimSpace(body.Login)
	if strings.Contains(login, "@") && !emailRegex.MatchString(login) {
		httpx.Error(w, http.StatusBadRequest, "invalid email format")
		return
	}

	u, hash, err := h.Repo.GetUserByLogin(r.Context(), body.Login)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err := repository.CheckPassword(hash, body.Password); err != nil {
		httpx.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	token, err := auth.NewToken()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server error")
		return
	}
	exp := time.Now().Add(auth.SessionDuration)
	_ = h.Repo.CreateSession(r.Context(), token, u.ID, exp.Unix())
	auth.SetSessionCookie(w, token, exp)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"user": u})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	token, ok := auth.ReadSessionCookie(r)
	if ok {
		_ = h.Repo.DeleteSession(r.Context(), token)
	}
	auth.ClearSessionCookie(w)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userIDFromRequest(r)
	if !ok {
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"user": nil})
		return
	}
	u, err := h.Repo.GetUserByID(r.Context(), uid)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"user": u})
}
