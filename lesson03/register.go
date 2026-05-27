package main

import (
	"database/sql"
	"fmt"
)

// RegisterUser создает пользователя и его профиль в одной транзакции
// Если не удалось создать профиль - пользователь не будет создан
func RegisterUser(db *sql.DB, name, email, bio, city string) (int, error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("RegisterUser Begin: %w", err)
	}

	defer tx.Rollback()

	var userID int
	err = tx.QueryRow(
		"INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
		name, email,
	).Scan(&userID)
	if err != nil {
		return 0, fmt.Errorf("RegisterUser insert user: %w", err)
	}

	_, err = tx.Exec(
		"INSERT INTO profiles (user_id, bio, city) VALUES ($1, $2, $3)",
		userID, bio, city,
	)
	if err != nil {
		return 0, fmt.Errorf("RegisterUser insert profile: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("RegisterUser Commit: %w", err)
	}
	return userID, nil

}
