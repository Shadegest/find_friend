package middleware

import (
	"context"
	"errors"
	"match-me/backend/internal/service"
	"net/http"
	"strings"
	"sync"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	userIDKey contextKey = "userID"
	tokenKey  contextKey = "tokenString"
)

var secret = []byte("supersecretkey")

// revokedTokens keeps track of revoked tokens
var revokedTokens = make(map[string]bool)
var revokedTokensLock sync.RWMutex //mutex to protect revokedTokens map from concurrent access

func OptionalAuthMiddleware(chatService *service.ChatService,
	next http.Handler) http.Handler { //allows requests without token, but if token is present it will be validated and userID will be set in context
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { //used for open endpoints and websocket connection
		tokenString, ok := tokenFromRequest(r)
		if tokenString == "" || !ok {
			next.ServeHTTP(w, r)
			return
		}

		ctx, err := ContextWithToken(r.Context(), tokenString)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		if userID, ok := GetUserID(ctx); ok {
			chatService.TouchOnline(userID)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequireAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenString, ok := tokenFromRequest(r)
		if tokenString == "" || !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx, err := ContextWithToken(r.Context(), tokenString)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ParseBearerToken(value string) (string, bool) {
	parts := strings.Split(value, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", false
	}
	return parts[1], true
}

func tokenFromRequest(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization") //bearer token
	if header != "" {
		return ParseBearerToken(header) // fallback to query param (used for websocket / testing)
	}

	token := r.URL.Query().Get("token")
	if token == "" {
		return "", false
	}

	return token, true
}

func ContextWithToken(ctx context.Context, tokenString string) (context.Context, error) {
	if IsTokenRevoked(tokenString) { //blacklist check
		return ctx, jwt.ErrTokenInvalidClaims
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secret, nil
	})

	if err != nil || !token.Valid {
		return ctx, jwt.ErrTokenInvalidClaims
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return ctx, jwt.ErrTokenInvalidClaims
	}

	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return ctx, jwt.ErrTokenInvalidClaims
	}

	return withAuthContext(ctx, int(userIDFloat), tokenString), nil
}

func withAuthContext(ctx context.Context, userID int, token string) context.Context {
	ctx = context.WithValue(ctx, userIDKey, userID)
	ctx = context.WithValue(ctx, tokenKey, token)
	ctx = context.WithValue(ctx, "userID", userID)
	ctx = context.WithValue(ctx, "tokenString", token)
	return ctx
}

func IsTokenRevoked(tokenString string) bool {
	revokedTokensLock.RLock()
	defer revokedTokensLock.RUnlock()
	return revokedTokens[tokenString]
}

func GetUserID(ctx context.Context) (int, bool) {
	userID, ok := ctx.Value(userIDKey).(int)
	return userID, ok
}

func RevokeTokenFromContext(ctx context.Context) bool { //blacklist token after logout
	tokenString, ok := ctx.Value(tokenKey).(string)
	if !ok || tokenString == "" {
		return false
	}

	revokedTokensLock.Lock()
	defer revokedTokensLock.Unlock()
	revokedTokens[tokenString] = true

	return true
}
