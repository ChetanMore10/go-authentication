package middleware

import (
	"context"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type ContextKey string

const UserIDKey ContextKey = "user_id"

// AuthMiddleware validates JWT authentication.
func AuthMiddleware(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// 1. Get Authorization header
		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			http.Error(w, "Authorization token required",
				http.StatusUnauthorized)
			return
		}

		// 2. Extract Bearer token
		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") ||
			strings.TrimSpace(parts[1]) == "" {

			http.Error(w, "Invalid authorization format",
				http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimSpace(parts[1])

		// 3. Get JWT secret
		secret := os.Getenv("JWT_SECRET")

		if secret == "" {
			http.Error(w, "Server configuration error",
				http.StatusInternalServerError)
			return
		}

		// 4. Validate JWT
		token, err := jwt.Parse(
			tokenString,
			func(token *jwt.Token) (interface{}, error) {
				return []byte(secret), nil
			},
			jwt.WithValidMethods([]string{"HS256"}),
		)

		if err != nil || token == nil || !token.Valid {
			http.Error(w, "Invalid or expired token",
				http.StatusUnauthorized)
			return
		}

		// 5. Extract claims
		claims, ok := token.Claims.(jwt.MapClaims)

		if !ok {
			http.Error(w, "Invalid token claims",
				http.StatusUnauthorized)
			return
		}

		// 6. Extract user ID
		userIDValue, ok := claims["user_id"].(float64)

		if !ok || userIDValue <= 0 ||
			userIDValue != float64(int(userIDValue)) {

			http.Error(w, "Invalid user ID",
				http.StatusUnauthorized)
			return
		}

		userID := int(userIDValue)

		// 7. Store user ID in context
		ctx := context.WithValue(
			r.Context(),
			UserIDKey,
			userID,
		)

		// 8. Call next handler
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// UserIDFromContext extracts user ID.
func UserIDFromContext(ctx context.Context) (int, bool) {

	userID, ok := ctx.Value(UserIDKey).(int)

	return userID, ok
}
