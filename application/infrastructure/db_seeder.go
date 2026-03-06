package infrastructure

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

type seedUser struct {
	username string
	password string
}

var defaultUsers = []seedUser{
	{username: "alice", password: "password123"},
}

// SeedUsers はテストユーザーが存在しない場合のみ挿入する
func SeedUsers(ctx context.Context, db *sql.DB) error {
	for _, u := range defaultUsers {
		var count int
		err := db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM users WHERE username = ?", u.username,
		).Scan(&count)
		if err != nil {
			return fmt.Errorf("failed infrastructure SeedUsers() check exists: %w", err)
		}
		if count > 0 {
			continue
		}

		hashed, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("failed infrastructure SeedUsers() bcrypt: %w", err)
		}

		_, err = db.ExecContext(ctx,
			"INSERT INTO users (username, password_hash) VALUES (?, ?)",
			u.username, string(hashed),
		)
		if err != nil {
			return fmt.Errorf("failed infrastructure SeedUsers() insert: %w", err)
		}

		log.Printf("seeded user: %s", u.username)
	}
	return nil
}
