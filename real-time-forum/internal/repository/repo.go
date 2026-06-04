package repository

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/gofrs/uuid/v5"
	"golang.org/x/crypto/bcrypt"

	"real-time-forum/internal/models"
)

type Repo struct {
	DB *sql.DB
}

func New(db *sql.DB) *Repo {
	return &Repo{DB: db}
}

func nowUnix() int64 { return time.Now().Unix() }

func (r *Repo) Migrate(ctx context.Context) error {
	// migrations are executed in main by reading file; kept here for interface completeness
	return nil
}

/* ---------- Users ---------- */

type CreateUserInput struct {
	Nickname  string
	Age       int
	Gender    string
	FirstName string
	LastName  string
	Email     string
	Password  string
}

func (r *Repo) CreateUser(ctx context.Context, in CreateUserInput) (*models.User, error) {
	in.Nickname = strings.TrimSpace(in.Nickname)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if in.Nickname == "" || in.Email == "" || in.Password == "" || in.FirstName == "" || in.LastName == "" || in.Gender == "" || in.Age <= 0 {
		return nil, errors.New("missing or invalid fields")
	}
	if len(in.Password) < 6 {
		return nil, errors.New("password must be at least 6 characters")
	}

	id := uuid.Must(uuid.NewV4()).String()
	pw, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	created := nowUnix()
	_, err = r.DB.ExecContext(ctx, `
		INSERT INTO users(id,nickname,age,gender,first_name,last_name,email,password_hash,created_at)
		VALUES(?,?,?,?,?,?,?,?,?)
	`, id, in.Nickname, in.Age, in.Gender, in.FirstName, in.LastName, in.Email, string(pw), created)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed: users.nickname") {
			return nil, errors.New("nickname already taken")
		}
		if strings.Contains(err.Error(), "UNIQUE constraint failed: users.email") {
			return nil, errors.New("email already taken")
		}
		return nil, err
	}
	return &models.User{
		ID: id, Nickname: in.Nickname, Age: in.Age, Gender: in.Gender,
		FirstName: in.FirstName, LastName: in.LastName, Email: in.Email, CreatedAt: created,
	}, nil
}

func (r *Repo) GetUserByLogin(ctx context.Context, login string) (*models.User, string, error) {
	login = strings.TrimSpace(login)
	if login == "" {
		return nil, "", sql.ErrNoRows
	}
	// login can be nickname or email
	row := r.DB.QueryRowContext(ctx, `
		SELECT id, nickname, age, gender, first_name, last_name, email, password_hash, created_at
		FROM users WHERE nickname = ? OR email = ?
	`, login, strings.ToLower(login))
	var u models.User
	var hash string
	if err := row.Scan(&u.ID, &u.Nickname, &u.Age, &u.Gender, &u.FirstName, &u.LastName, &u.Email, &hash, &u.CreatedAt); err != nil {
		return nil, "", err
	}
	return &u, hash, nil
}

func (r *Repo) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	row := r.DB.QueryRowContext(ctx, `SELECT id, nickname, age, gender, first_name, last_name, email, created_at FROM users WHERE id=?`, id)
	var u models.User
	if err := row.Scan(&u.ID, &u.Nickname, &u.Age, &u.Gender, &u.FirstName, &u.LastName, &u.Email, &u.CreatedAt); err != nil {
		return nil, err
	}
	return &u, nil
}

/* ---------- Sessions ---------- */

func (r *Repo) CreateSession(ctx context.Context, token string, userID string, expiresAt int64) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO sessions(token,user_id,created_at,expires_at) VALUES(?,?,?,?)`,
		token, userID, nowUnix(), expiresAt)
	return err
}

func (r *Repo) DeleteSession(ctx context.Context, token string) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM sessions WHERE token=?`, token)
	return err
}

func (r *Repo) GetUserIDBySession(ctx context.Context, token string) (string, error) {
	row := r.DB.QueryRowContext(ctx, `SELECT user_id, expires_at FROM sessions WHERE token=?`, token)
	var uid string
	var exp int64
	if err := row.Scan(&uid, &exp); err != nil {
		return "", err
	}
	if exp < nowUnix() {
		_, _ = r.DB.ExecContext(ctx, `DELETE FROM sessions WHERE token=?`, token)
		return "", sql.ErrNoRows
	}
	return uid, nil
}

/* ---------- Posts ---------- */

func (r *Repo) CreatePost(ctx context.Context, userID, title, content, category string) (*models.Post, error) {
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)
	category = strings.TrimSpace(category)
	if title == "" || content == "" || category == "" {
		return nil, errors.New("missing fields")
	}
	ts := nowUnix()
	res, err := r.DB.ExecContext(ctx, `
		INSERT INTO posts(user_id,title,content,category,created_at) VALUES(?,?,?,?,?)
	`, userID, title, content, category, ts)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()

	// include nickname
	var nick string
	_ = r.DB.QueryRowContext(ctx, `SELECT nickname FROM users WHERE id=?`, userID).Scan(&nick)

	return &models.Post{ID: id, UserID: userID, Nickname: nick, Title: title, Content: content, Category: category, CreatedAt: ts}, nil
}

func (r *Repo) ListPosts(ctx context.Context, limit int) ([]models.Post, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := r.DB.QueryContext(ctx, `
		SELECT p.id, p.user_id, u.nickname, p.title, p.content, p.category, p.created_at
		FROM posts p
		JOIN users u ON u.id = p.user_id
		ORDER BY p.created_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Nickname, &p.Title, &p.Content, &p.Category, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (r *Repo) ListPostsByCategory(ctx context.Context, category string, limit int) ([]models.Post, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	category = strings.TrimSpace(category)

	query := `
		SELECT p.id, p.user_id, u.nickname, p.title, p.content, p.category, p.created_at
		FROM posts p
		JOIN users u ON u.id = p.user_id
	`
	args := []any{}

	if category != "" {
		query += ` WHERE p.category = ? `
		args = append(args, category)
	}

	query += ` ORDER BY p.created_at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Nickname, &p.Title, &p.Content, &p.Category, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (r *Repo) GetPost(ctx context.Context, id int64) (*models.Post, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT p.id, p.user_id, u.nickname, p.title, p.content, p.category, p.created_at
		FROM posts p JOIN users u ON u.id = p.user_id
		WHERE p.id=?
	`, id)
	var p models.Post
	if err := row.Scan(&p.ID, &p.UserID, &p.Nickname, &p.Title, &p.Content, &p.Category, &p.CreatedAt); err != nil {
		return nil, err
	}
	return &p, nil
}

/* ---------- Comments ---------- */

func (r *Repo) CreateComment(ctx context.Context, userID string, postID int64, content string) (*models.Comment, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, errors.New("missing content")
	}
	ts := nowUnix()
	res, err := r.DB.ExecContext(ctx, `
		INSERT INTO comments(post_id,user_id,content,created_at) VALUES(?,?,?,?)
	`, postID, userID, content, ts)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	var nick string
	_ = r.DB.QueryRowContext(ctx, `SELECT nickname FROM users WHERE id=?`, userID).Scan(&nick)
	return &models.Comment{ID: id, PostID: postID, UserID: userID, Nickname: nick, Content: content, CreatedAt: ts}, nil
}

func (r *Repo) ListComments(ctx context.Context, postID int64, limit int) ([]models.Comment, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := r.DB.QueryContext(ctx, `
		SELECT c.id, c.post_id, c.user_id, u.nickname, c.content, c.created_at
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE c.post_id=?
		ORDER BY c.created_at ASC
		LIMIT ?
	`, postID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Comment
	for rows.Next() {
		var c models.Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Nickname, &c.Content, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

/* ---------- Messages ---------- */

func (r *Repo) CreateMessage(ctx context.Context, senderID, receiverID, content string) (*models.Message, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, errors.New("empty message")
	}
	ts := nowUnix()
	res, err := r.DB.ExecContext(ctx, `
		INSERT INTO messages(sender_id,receiver_id,content,created_at) VALUES(?,?,?,?)
	`, senderID, receiverID, content, ts)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()

	var senderNick string
	_ = r.DB.QueryRowContext(ctx, `SELECT nickname FROM users WHERE id=?`, senderID).Scan(&senderNick)

	return &models.Message{
		ID: id, SenderID: senderID, SenderName: senderNick, ReceiverID: receiverID, Content: content, CreatedAt: ts,
	}, nil
}

// List messages between two users.
//
// Ordering guarantee (important for the audit): this returns messages in
// chronological order (oldest -> newest).
//
// Pagination: pass (beforeTs, beforeID) to load older messages.
// The filter is exclusive, meaning the message (beforeTs,beforeID) itself is not returned.
// Pass beforeTs=0 (and beforeID=0) to get the latest messages.
func (r *Repo) ListMessagesBetween(ctx context.Context, a, b string, beforeTs int64, beforeID int64, limit int) ([]models.Message, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	args := []any{a, b, b, a}
	q := `
		SELECT m.id, m.sender_id, u.nickname, m.receiver_id, m.content, m.created_at
		FROM messages m
		JOIN users u ON u.id = m.sender_id
		WHERE (m.sender_id=? AND m.receiver_id=?) OR (m.sender_id=? AND m.receiver_id=?)
	`
	if beforeTs > 0 {
		// created_at is stored in seconds, so multiple messages can share the same timestamp.
		// Use (created_at,id) as a stable cursor.
		if beforeID > 0 {
			q += ` AND (m.created_at < ? OR (m.created_at = ? AND m.id < ?)) `
			args = append(args, beforeTs, beforeTs, beforeID)
		} else {
			q += ` AND m.created_at < ? `
			args = append(args, beforeTs)
		}
	}
	// NOTE: created_at is stored in seconds. Multiple messages can share the same timestamp
	// (especially when users send messages quickly). Add a stable tie-breaker using id so
	// ordering is deterministic across refreshes.
	q += ` ORDER BY m.created_at DESC, m.id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tmp []models.Message
	for rows.Next() {
		var m models.Message
		if err := rows.Scan(&m.ID, &m.SenderID, &m.SenderName, &m.ReceiverID, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		tmp = append(tmp, m)
	}
	// We queried DESC to apply LIMIT efficiently. Reverse to ASC for the UI.
	for i, j := 0, len(tmp)-1; i < j; i, j = i+1, j-1 {
		tmp[i], tmp[j] = tmp[j], tmp[i]
	}
	return tmp, nil
}

// List all users excluding current user, and compute last message time with current user.
func (r *Repo) ListChatUsers(ctx context.Context, currentUserID string) ([]models.ChatUser, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT id, nickname FROM users WHERE id <> ?`, currentUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type u struct{ id, nick string }
	var users []u
	for rows.Next() {
		var x u
		if err := rows.Scan(&x.id, &x.nick); err != nil {
			return nil, err
		}
		users = append(users, x)
	}
	// For each user, get last message timestamp with current user
	out := make([]models.ChatUser, 0, len(users))
	for _, x := range users {
		var ts sql.NullInt64
		_ = r.DB.QueryRowContext(ctx, `
			SELECT MAX(created_at) FROM messages
			WHERE (sender_id=? AND receiver_id=?) OR (sender_id=? AND receiver_id=?)
		`, currentUserID, x.id, x.id, currentUserID).Scan(&ts)
		var ptr *int64
		if ts.Valid {
			v := ts.Int64
			ptr = &v
		}
		out = append(out, models.ChatUser{ID: x.id, Nickname: x.nick, Online: false, LastMessageAt: ptr})
	}
	// sort: last message desc; if nil, alpha by nickname
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.LastMessageAt != nil && b.LastMessageAt != nil {
			if *a.LastMessageAt == *b.LastMessageAt {
				return strings.ToLower(a.Nickname) < strings.ToLower(b.Nickname)
			}
			return *a.LastMessageAt > *b.LastMessageAt
		}
		if a.LastMessageAt != nil && b.LastMessageAt == nil {
			return true
		}
		if a.LastMessageAt == nil && b.LastMessageAt != nil {
			return false
		}
		return strings.ToLower(a.Nickname) < strings.ToLower(b.Nickname)
	})
	return out, nil
}

func CheckPassword(hash string, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
