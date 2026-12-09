
package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"go-authentication/utils"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Message string `json:"message"`
	Token   string `json:"token"`
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
}

func LoginHandler(pool *pgxpool.Pool) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		// 1. Check HTTP method
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed",
				http.StatusMethodNotAllowed)
			return
		}

		// 2. Read request body
		var req LoginRequest

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "Invalid request body",
				http.StatusBadRequest)
			return
		}

		// 3. Validate input
		req.Email = strings.TrimSpace(req.Email)

		if req.Email == "" || req.Password == "" {
			http.Error(w, "Email and password are required",
				http.StatusBadRequest)
			return
		}

		// 4. Find user by email
		var id int
		var name string
		var email string
		var hashedPassword string

		err = pool.QueryRow(
			r.Context(),
			`SELECT id, name, email, password
			 FROM users
			 WHERE email = $1`,
			req.Email,
		).Scan(&id, &name, &email, &hashedPassword)

		if err != nil {
			if err == pgx.ErrNoRows {
				http.Error(w, "Invalid email or password",
					http.StatusUnauthorized)
				return
			}

			http.Error(w, "Internal server error",
				http.StatusInternalServerError)
			return
		}

		// 5. Compare password with bcrypt hash
		err = bcrypt.CompareHashAndPassword(
			[]byte(hashedPassword),
			[]byte(req.Password),
		)

		if err != nil {
			http.Error(w, "Invalid email or password",
				http.StatusUnauthorized)
			return
		}

		// 6. Generate JWT token
		token, err := utils.GenerateJWT(id, email)

		if err != nil {
			http.Error(w, "Failed to generate token",
				http.StatusInternalServerError)
			return
		}

		// 7. Return successful login response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(LoginResponse{
			Message: "Login successful",
			Token:   token,
			ID:      id,
			Name:    name,
			Email:   email,
		})
	}
}
