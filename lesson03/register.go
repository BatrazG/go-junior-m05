package main

import (
	"database/sql"
	"errors"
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

// RegisterUserWithRole создает пользователя, его профиль и привязку к роли
// в рамках одной транзакции. Возвращает id созданного пользователя.
// При любой ошибке вся операция откатывается целиком.
func RegisterUserWithRole(db *sql.DB, name, email, bio, city, roleName string) (int, error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("RegisterUserWithRole Begin: %w", err)
	}
	// Безопасно: после успешного Commit Rollback вернет sql.ErrTxDone и будет проигнорирован.
	defer tx.Rollback()

	// 1. Проверяем роль до любых вставок — если ее нет, нет смысла трогать users/profiles.
	var roleID int
	err = tx.QueryRow(
		"SELECT id FROM roles WHERE name = $1",
		roleName,
	).Scan(&roleID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Отдельная ветка для «бизнес-ошибки»: роль не найдена — это не сбой БД.
			return 0, fmt.Errorf("RegisterUserWithRole: role %q not found", roleName)
		}
		return 0, fmt.Errorf("RegisterUserWithRole select role: %w", err)
	}

	// 2. Создаём пользователя и сразу забираем сгенерированный id через RETURNING.
	var userID int
	err = tx.QueryRow(
		"INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
		name, email,
	).Scan(&userID)
	if err != nil {
		return 0, fmt.Errorf("RegisterUserWithRole insert user: %w", err)
	}

	// 3. Создаём профиль, связанный с пользователем по FK user_id.
	if _, err := tx.Exec(
		"INSERT INTO profiles (user_id, bio, city) VALUES ($1, $2, $3)",
		userID, bio, city,
	); err != nil {
		return 0, fmt.Errorf("RegisterUserWithRole insert profile: %w", err)
	}

	// 4. Привязываем пользователя к роли через таблицу-связку user_roles.
	if _, err := tx.Exec(
		"INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)",
		userID, roleID,
	); err != nil {
		return 0, fmt.Errorf("RegisterUserWithRole insert user_roles: %w", err)
	}

	// Коммит — единственная точка, после которой изменения видны другим транзакциям.
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("RegisterUserWithRole commit: %w", err)
	}

	return userID, nil
}
