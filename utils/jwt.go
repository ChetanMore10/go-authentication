package utils

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// GenerateJWT creates a JWT token for the authenticated user.
func GenerateJWT(userID int, email string) (string, error) {

	// 1. Validate user ID
	if userID <= 0 {
		return "", errors.New("invalid user ID")
	}

	// 2. Read JWT secret from environment
	secret := os.Getenv("JWT_SECRET")

	if secret == "" {
		return "", errors.New("JWT_SECRET is not configured")
	}

	// 3. Read token expiry from environment
	expiryHours := 24

	if expiry := os.Getenv("JWT_EXPIRY"); expiry != "" {
		value, err := strconv.Atoi(expiry)

		if err != nil || value <= 0 {
			return "", errors.New("invalid JWT_EXPIRY value")
		}

		expiryHours = value
	}

	// 4. Create JWT claims
	now := time.Now()

	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"iat":     now.Unix(),
		"exp":     now.Add(time.Duration(expiryHours) * time.Hour).Unix(),
	}

	// 5. Create JWT token using HS256
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	// 6. Sign token using secret key
	tokenString, err := token.SignedString([]byte(secret))

	if err != nil {
		return "", err
	}

	return tokenString, nil
}
