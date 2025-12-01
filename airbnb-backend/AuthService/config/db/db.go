package config

import (
	env "AuthService/config/env"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// SetupDB connects to a PostgreSQL database (Neon-compatible).
func SetupDB() (*sql.DB, error) {
	user := env.GetString("DB_USER", "postgres")
	pass := env.GetString("DB_PASS", "")
	addr := env.GetString("DB_ADDR", "localhost:5432")
	name := env.GetString("DB_NAME", "auth_db")

	// Neon requires SSL; disable only for local dev
	sslmode := env.GetString("DB_SSLMODE", "require")

	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=%s", user, pass, addr, name, sslmode)

	fmt.Println("Connecting to PostgreSQL:", addr)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		fmt.Println("Error connecting to PostgreSQL:", err)
		return nil, err
	}

	if err := db.Ping(); err != nil {
		fmt.Println("Error pinging PostgreSQL:", err)
		return nil, err
	}

	fmt.Println("Connected to PostgreSQL at", addr)
	return db, nil
}
