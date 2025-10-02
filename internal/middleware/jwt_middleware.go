package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/example/library-management/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

// ctxKey is a typed key for context values to avoid collisions.
type ctxKey string

const UserCtxKey ctxKey = "user"

// GetUserFromContext extracts the username (sub claim) put by the JWT middleware.
func GetUserFromContext(ctx context.Context) string {
	if u, ok := ctx.Value(UserCtxKey).(string); ok {
		return u
	}
	return ""
}

// JWTMiddleware validates the Authorization: Bearer <token> header and places the
// token's "sub" claim into the request context under UserCtxKey.
func JWTMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			http.Error(w, "missing Authorization header", http.StatusUnauthorized)
			return
		}

		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			http.Error(w, "invalid Authorization header", http.StatusUnauthorized)
			return
		}
		tokenStr := parts[1]

		parser := jwt.NewParser()
		claims := jwt.MapClaims{}

		tok, err := parser.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenSignatureInvalid
			}
			return config.JWTSecret, nil
		})
		if err != nil || !tok.Valid {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		sub, _ := claims["sub"].(string)
		ctx := context.WithValue(r.Context(), UserCtxKey, sub)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
