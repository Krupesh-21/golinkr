package auth

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Krupesh-21/golinkr/internal/db"
	"github.com/Krupesh-21/golinkr/internal/models"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandlers struct{ jwt *JWTService }

func NewAuthHandlers(j *JWTService) *AuthHandlers { return &AuthHandlers{jwt: j} }

func (h *AuthHandlers) Register(w http.ResponseWriter, r *http.Request) {
	var req struct{ Email, Password string }

	json.NewDecoder(r.Body).Decode(&req)

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	id := uuid.NewString()

	d, _ := db.Get()

	d.ExecContext(r.Context(),
		`INSERT INTO users (id, email, password_hash) VALUES(?, ?, ?)`,
		id, req.Email, hash,
	)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": id})
}

func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {
	var req struct{ Email, Password string }

	json.NewDecoder(r.Body).Decode(&req)

	var user models.User
	d, _ := db.Get()

	d.QueryRowContext(r.Context(),
		`SELECT id, email, password_hash, token_version FROM users WHERE email=?`,
		req.Email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.TokenVersion)

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	access, refreshJTI, _ := h.jwt.GenerateTokenPair(r.Context(), user.ID, user.Email)

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshJTI,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
		MaxAge:   int(h.jwt.refreshTTL.Seconds()),
	})

	json.NewEncoder(w).Encode(map[string]string{"access_token": access})
}

func (h *AuthHandlers) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie("refresh_token")
	if cookie == nil {
		http.Error(w, "No refresh token", http.StatusUnauthorized)
		return
	}

	var userID string
	d, _ := db.Get()

	d.QueryRowContext(r.Context(),
		`SELECT user_id from refresh_tokens WHERE jti = ? AND expires_at > ? AND revoked = FALSE`,
		cookie.Value, time.Now().UTC(),
	).Scan(&userID)

	if userID == "" {
		http.Error(w, "Invalid refresh token", http.StatusUnauthorized)
		return
	}

	h.jwt.store.RevokeRefreshToken(r.Context(), cookie.Value) // rotation

	access, newJTI, _ := h.jwt.GenerateTokenPair(r.Context(), userID, "")

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    newJTI,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
		MaxAge:   int(h.jwt.refreshTTL.Seconds()),
	})
	json.NewEncoder(w).Encode(map[string]string{"access_token": access})
}

func (h *AuthHandlers) Logout(w http.ResponseWriter, r *http.Request) {
	claims := GetUserClaims(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	h.jwt.store.BlackList(r.Context(), claims.ID, claims.ExpiresAt.Time)
	http.SetCookie(w, &http.Cookie{
		Name:   "refresh_token",
		MaxAge: -1,
		Path:   "/",
	})
	w.WriteHeader(http.StatusOK)
}
