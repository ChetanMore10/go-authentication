package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"go-authentication/middleware"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProfileResponse struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// ProfileHandler returns authenticated user profile.
func ProfileHandler(pool *pgxpool.Pool) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		// 1. Check HTTP method
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed",
				http.StatusMethodNotAllowed)
			return
		}

		// 2. Get authenticated user ID
		userID, ok := middleware.UserIDFromContext(r.Context())

		if !ok {
			http.Error(w, "Unauthorized",
				http.StatusUnauthorized)
			return
		}

		// 3. Fetch user from PostgreSQL
		var profile ProfileResponse

		err := pool.QueryRow(
			r.Context(),
			`SELECT id, name, email, created_at
			 FROM users
			 WHERE id = $1`,
			userID,
		).Scan(
			&profile.ID,
			&profile.Name,
			&profile.Email,
			&profile.CreatedAt,
		)

		if err != nil {
			if err == pgx.ErrNoRows {
				http.Error(w, "User not found",
					http.StatusNotFound)
				return
			}

			http.Error(w, "Internal server error",
				http.StatusInternalServerError)
			return
		}

		// 4. Return profile
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(profile)
	}
}
