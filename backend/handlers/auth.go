package handlers

import (
	"database/sql"
	"encoding/json"
	"greenapple-backend/db"
	"greenapple-backend/middleware"
	"greenapple-backend/models"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type signupRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

func Signup(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req signupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid request body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || req.Password == "" || req.Name == "" {
		badRequest(w, "name, email and password are required")
		return
	}
	if len(req.Password) < 6 {
		badRequest(w, "password must be at least 6 characters")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		serverError(w, "failed to hash password")
		return
	}

	var id int64
	err = db.DB.QueryRow(
		`INSERT INTO users (email, password_hash, name, phone) VALUES (?,?,?,?) RETURNING id`,
		req.Email, string(hash), req.Name, req.Phone,
	).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(map[string]string{"error": "email already registered"})
			return
		}
		serverError(w, "failed to create user")
		return
	}

	user := &models.User{ID: id, Email: req.Email, Name: req.Name, Phone: req.Phone, Role: models.RoleUser, IsActive: true}
	token, err := generateToken(id, string(models.RoleUser))
	if err != nil {
		serverError(w, "failed to generate token")
		return
	}

	setAuthCookie(w, token)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(authResponse{Token: token, User: user})
}

func Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid request body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	var (
		id              int64
		passwordHash    string
		name            string
		phone           string
		role            string
		isActive        bool
		passwordChanged bool
	)
	err := db.DB.QueryRow(
		`SELECT id, password_hash, name, COALESCE(phone,''), role, is_active, password_changed FROM users WHERE email = ?`,
		req.Email,
	).Scan(&id, &passwordHash, &name, &phone, &role, &isActive, &passwordChanged)
	if err == sql.ErrNoRows {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid email or password"})
		return
	}
	if err != nil {
		serverError(w, "db error")
		return
	}
	if !isActive {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]string{"error": "account is disabled"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid email or password"})
		return
	}

	token, err := generateToken(id, role)
	if err != nil {
		serverError(w, "failed to generate token")
		return
	}

	user := &models.User{ID: id, Email: req.Email, Name: name, Phone: phone, Role: models.Role(role), IsActive: isActive, PasswordChanged: passwordChanged}
	setAuthCookie(w, token)
	json.NewEncoder(w).Encode(authResponse{Token: token, User: user})
}

func Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "logged out"})
}

func Me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	claims := middleware.GetClaims(r)
	if claims == nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	var u models.User
	err := db.DB.QueryRow(
		`SELECT id, email, name, COALESCE(phone,''), role, is_active, password_changed, created_at FROM users WHERE id = ?`,
		claims.UserID,
	).Scan(&u.ID, &u.Email, &u.Name, &u.Phone, &u.Role, &u.IsActive, &u.PasswordChanged, &u.CreatedAt)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "user not found"})
		return
	}

	json.NewEncoder(w).Encode(u)
}

func generateToken(userID int64, role string) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	claims := &middleware.Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func setAuthCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    token,
		Path:     "/",
		MaxAge:   86400, // 24h
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

func ChangePassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	claims := middleware.GetClaims(r)
	if claims == nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	var body struct {
		NewPassword string `json:"newPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		badRequest(w, "invalid request body")
		return
	}
	if len(body.NewPassword) < 6 {
		badRequest(w, "password must be at least 6 characters")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(body.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		serverError(w, "failed to hash password")
		return
	}

	_, err = db.DB.Exec(
		`UPDATE users SET password_hash=?, password_changed=1, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		string(hash), claims.UserID,
	)
	if err != nil {
		serverError(w, "failed to update password")
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"status": "password updated"})
}

func badRequest(w http.ResponseWriter, msg string) {
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func serverError(w http.ResponseWriter, msg string) {
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
