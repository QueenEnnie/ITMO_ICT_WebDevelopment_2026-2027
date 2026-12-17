package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type authHandler struct {
	db *pgxpool.Pool
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func readJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(value); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return false
	}
	return true
}

func (h *authHandler) register(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &input) {
		return
	}

	input.Username = strings.TrimSpace(input.Username)
	input.Name = strings.TrimSpace(input.Name)

	if input.Username == "" || input.Name == "" || len([]rune(input.Password)) < 8 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "username and name are required; password must contain at least 8 characters",
		})
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid password"})
		return
	}

	var id int64
	err = h.db.QueryRow(
		r.Context(),
		`INSERT INTO users (username, name, password_hash, role)
		 VALUES ($1, $2, $3, 'reader')
		 RETURNING id`,
		input.Username, input.Name, string(passwordHash),
	).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "username is unavailable"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":       id,
		"username": input.Username,
		"name":     input.Name,
		"role":     "reader",
	})
}

func (h *authHandler) login(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if !readJSON(w, r, &input) {
		return
	}

	var userID int64
	var passwordHash string
	var active bool
	err := h.db.QueryRow(
		r.Context(),
		`SELECT id, password_hash, is_active
		 FROM users WHERE username = $1`,
		strings.TrimSpace(input.Username),
	).Scan(&userID, &passwordHash, &active)

	if err != nil || !active ||
		bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password)) != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}

	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot create token"})
		return
	}

	token := hex.EncodeToString(randomBytes)
	tokenHash := sha256.Sum256([]byte(token))
	expiresAt := time.Now().Add(24 * time.Hour)

	_, err = h.db.Exec(
		r.Context(),
		`INSERT INTO access_tokens (user_id, token_hash, expires_at)
		 VALUES ($1, $2, $3)`,
		userID, hex.EncodeToString(tokenHash[:]), expiresAt,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot save token"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"token":      token,
		"expires_at": expiresAt,
	})
}

func (h *authHandler) authenticate(r *http.Request) (int64, string, error) {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return 0, "", errors.New("missing bearer token")
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if token == "" {
		return 0, "", errors.New("empty token")
	}

	tokenHash := sha256.Sum256([]byte(token))
	hash := hex.EncodeToString(tokenHash[:])

	var userID int64
	err := h.db.QueryRow(
		r.Context(),
		`SELECT u.id
		 FROM access_tokens AS t
		 JOIN users AS u ON u.id = t.user_id
		 WHERE t.token_hash = $1
		   AND t.expires_at > CURRENT_TIMESTAMP
		   AND u.is_active = TRUE`,
		hash,
	).Scan(&userID)

	if err != nil {
		return 0, "", err
	}
	return userID, hash, nil
}

func (h *authHandler) me(w http.ResponseWriter, r *http.Request) {
	userID, _, err := h.authenticate(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	var username, name, role string
	err = h.db.QueryRow(
		r.Context(),
		`SELECT username, name, role FROM users WHERE id = $1`,
		userID,
	).Scan(&username, &name, &role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "database error"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":       userID,
		"username": username,
		"name":     name,
		"role":     role,
	})
}

func (h *authHandler) updateMe(w http.ResponseWriter, r *http.Request) {
	userID, _, err := h.authenticate(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	var input struct {
		Username *string `json:"username"`
		Name     *string `json:"name"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if input.Username == nil && input.Name == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "empty update"})
		return
	}
	if input.Username != nil {
		*input.Username = strings.TrimSpace(*input.Username)
		if *input.Username == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "username is required"})
			return
		}
	}
	if input.Name != nil {
		*input.Name = strings.TrimSpace(*input.Name)
		if *input.Name == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
			return
		}
	}
	var username, name, role string
	err = h.db.QueryRow(r.Context(), `
		UPDATE users
		SET username = COALESCE($1, username), name = COALESCE($2, name)
		WHERE id = $3
		RETURNING username, name, role
	`, input.Username, input.Name, userID).Scan(&username, &name, &role)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "username is unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id": userID, "username": username, "name": name, "role": role,
	})
}

func (h *authHandler) changePassword(w http.ResponseWriter, r *http.Request) {
	userID, _, err := h.authenticate(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	var input struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if len([]rune(input.NewPassword)) < 8 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "password must contain at least 8 characters"})
		return
	}
	var currentHash string
	if h.db.QueryRow(r.Context(), "SELECT password_hash FROM users WHERE id=$1", userID).Scan(&currentHash) != nil ||
		bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(input.CurrentPassword)) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "current password is incorrect"})
		return
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid password"})
		return
	}
	if _, err = h.db.Exec(r.Context(), "UPDATE users SET password_hash=$1 WHERE id=$2", string(newHash), userID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "database error"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *authHandler) logout(w http.ResponseWriter, r *http.Request) {
	_, hash, err := h.authenticate(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	_, err = h.db.Exec(
		r.Context(),
		`DELETE FROM access_tokens WHERE token_hash = $1`,
		hash,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "database error"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
