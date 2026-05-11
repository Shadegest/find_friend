package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	"match-me/backend/internal/middleware"
	"match-me/backend/internal/service"
)

var googleOAuthService = service.NewGoogleOAuthService(
	os.Getenv("GOOGLE_CLIENT_ID"),
	os.Getenv("GOOGLE_CLIENT_SECRET"),
	os.Getenv("GOOGLE_REDIRECT_URL"),
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		http.Error(w, "email and password required", http.StatusBadRequest)
		return
	}

	if len(req.Password) < 6 {
		http.Error(w, "password too short", http.StatusBadRequest)
		return
	}

	user, err := h.authService.Register(ctx, req.Email, req.Password)
	if err != nil {
		log.Println("Register error:", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	token, err := service.GenerateToken(user.ID)
	if err != nil {
		log.Println("Token error:", err)
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"token": token,
		"id":    strconv.Itoa(user.ID),
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		http.Error(w, "email and password required", http.StatusBadRequest)
		return
	}

	user, err := h.authService.Login(ctx, req.Email, req.Password)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := service.GenerateToken(user.ID)
	if err != nil {
		log.Println("Token error:", err)
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"token": token,
		"id":    strconv.Itoa(user.ID),
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if !middleware.RevokeTokenFromContext(r.Context()) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func GoogleLoginHandler(w http.ResponseWriter, r *http.Request) {
	state := "random"
	url := googleOAuthService.GetAuthURL(state)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func GoogleCallbackHandler(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Code not found", http.StatusBadRequest)
		return
	}
	token, err := googleOAuthService.ExchangeCode(ctx, code)
	if err != nil {
		http.Error(w, "Failed to exchange code", http.StatusInternalServerError)
		return
	}
	// TODO: получить userinfo по токену, создать/найти пользователя, выдать JWT
	w.Write([]byte("Google OAuth success! Token: " + token.AccessToken))
}
