package main

import (
	"database/sql"
	"fmt"
)

// setupAccounts создает таблицу и двух пользователей с балансом для demo
func setupAccounts(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS accounts (
			id SERIAL PRIMARY KEY,
			owner TEXT NOT NULL,
			balance BIGINT NOT NULL CHECK(balance >= 0)
		)
	`)
	if err != nil {
		return fmt.Errorf("setupAccounts create: %w", err)
	}

	_, err = db.Exec(`TRUNCATE accounts RESTART IDENTITY`)
	if err != nil {
		return fmt.Errorf("setupAccounts truncate: %w", err)
	}

	_, err = db.Exec(`
		INSERT INTO accounts (owner, balance) VALUES
		('Arina', 1000),
		('Vova', 500)
	`)
	if err != nil {
		return fmt.Errorf("setupAccounts seed: %w", err)
	}

	return nil
}

// Transfer переводит сумму amount со счета fromID на счет toID в одной транзакции
func Transfer(db *sql.DB, fromID, toID int, amount int64) error {
	// 1. Открываем транзакцию
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("transfer Begin: %w", err)
	}

	// 2. Страховка: если выйдем из функции - все откатится
	// Если сделаем commit, Rollback вернет ErrTxDone, это безопасно
	defer tx.Rollback()

	// 3. Списываем с отправителяTransfer
	_, err = tx.Exec(
		`UPDATE accounts SET balance = balance - $1 WHERE id = $2`,
		amount, fromID,
	)
	if err != nil {
		return fmt.Errorf("Transfer withdraw: %w", err)
	}

	// 4. Начисляем получателю
	_, err = tx.Exec(
		"UPDATE accounts SET balance = balance + $1 WHERE id = $2",
		amount, toID,
	)
	if err != nil {
		return fmt.Errorf("Transfer deposit: %w", err)
	}

	// 5. Фиксируем
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("Transfer commit: %w", err)
	}

	return nil
}

func printAccounts(db *sql.DB) {
	rows, err := db.Query("SELECT id, owner, balance FROM accounts ORDER BY id ")
	if err != nil {
		fmt.Println("printAccounts: ", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var owner string
		var balance int64
		_ = rows.Scan(&id, &owner, &balance)
		fmt.Printf("[%d] %s %d\n", id, owner, balance)
	}
}
