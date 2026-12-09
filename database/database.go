
package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func ConnectDB() (*pgxpool.Pool, error) {

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		return nil, err
	}

	// Read database configuration
	connString := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
	)

	// Connect to PostgreSQL using a connection pool
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, err
	}

	// Ensure the users table exists
	if err := EnsureSchema(pool); err != nil {
		pool.Close()
		return nil, err
	}

	fmt.Println("PostgreSQL connected successfully")

	return pool, nil
}

// EnsureSchema creates the users table if it does not already exist.
func EnsureSchema(pool *pgxpool.Pool) error {

	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(150) NOT NULL UNIQUE,
		password VARCHAR(200) NOT NULL,
		created_at TIMESTAMP WITHOUT TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := pool.Exec(context.Background(), schema)
	return err
}
