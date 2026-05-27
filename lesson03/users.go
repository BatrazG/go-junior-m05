package main

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// User отражает строку таблицы Users
type User struct {
	ID        int
	Name      string
	Email     string
	CreatedAt time.Time
}

// CreateUser добавляет нового пользователя и возвращает его ID
func CreateUser(db *sql.DB, name, email string) (int, error) {
	var id int

	// Используем QueryRow + RETURNING вместо Exec + LastInsertId
	// LastInsertId не поддерживается PostgreSQL в стандартном driver
	err := db.QueryRow(
		"INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
		name, email,
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("CreateUser: %w", err)
	}

	return id, nil
}

/*func GetUserByID_Broken(db *sql.DB, id int) (*User, error) {
	var u User
	row := db.QueryRow("Select id, name, email, created_at FROM users WHERE id = $1", id)

	err := row.Scan(u.ID, u.Name, u.Email, u.CreatedAt)
	if err != nil {
		fmt.Print("error: ", err)
		return nil, err
	}
	return &u, nil
}*/

func GetUserByID(db *sql.DB, id int) (*User, error) {
	var u User
	row := db.QueryRow("SELECT id, name, email, created_at FROM users WHERE id = $1", id)

	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		// ПОльзователь отсутствует - это нормальная ситуация
		return nil, fmt.Errorf("пользователь с id=%d не найден", id)
	}
	if err != nil {
		return nil, fmt.Errorf("GetUser %w", err)
	}
	return &u, nil
}

// [CHANGE-CRUD] GetUserByEmail ищет пользователя по адресу электронной почты
func GetUserByEmail(db *sql.DB, email string) (*User, error) {
	var u User
	row := db.QueryRow("SELECT id, name, email, created_at FROM users WHERE email = $1", email)
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("пользователь с email %s не найден", email)
	}
	if err != nil {
		return nil, fmt.Errorf("GetUserByEmail %w", err)
	}
	return &u, nil
}

// GetAllUsers возвращает всех пользователей из таблицы
func GetAllUsers(db *sql.DB) ([]User, error) {
	rows, err := db.Query("SELECT id, name, email, created_at FROM users")
	if err != nil {
		return nil, fmt.Errorf("GetAllUsers - ошибка запроса: %w", err)
	}
	defer rows.Close() // Гарантируем закрытие курсора при любом исходе

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("GetALLuSERS - ошибка сканирования: %w", err)
		}
		users = append(users, u)
	}

	// Проверяем ошибки, возникшие в процессе итерации по строкам
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetAllUsers - ошибка итерации: %w", err)
	}

	return users, nil
}

// GetUsersByNamePrefix возвращает всех пользователей, имена кокторых начинаются с заданного префикса
func GetUsersByNamePrefix(db *sql.DB, prefix string) ([]User, error) {
	rows, err := db.Query(
		"SELECT id, name, email, created_at FROM users WHERE name ILIKE $1",
		prefix+"%",
	)
	if err != nil {
		return nil, fmt.Errorf("GetUsersByNamePrefix - ошибка запроса: %w", err)
	}
	defer rows.Close() // Гарантируем закрытие курсора при любом исходе

	users := make([]User, 0) // пустой срез, чтобы при отсутствии совпадений вернуть [] и nil
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("GetUsersByNamePrefix - ошибка сканирования: %w", err)
		}
		users = append(users, u)
	}

	// Проверяем ошибки, возникшие в процессе итерации по строкам
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetUsersByNamePrefix - ошибка итерации: %w", err)
	}

	return users, nil
}

// [CHANGE_CRUD] UpdateUserEmail обновляет email пользователя по ID
func UpdateUserEmail(db *sql.DB, id int, newEmail string) error {
	result, err := db.Exec(
		"UPDATE users SET email = $1 WHERE id = $2",
		newEmail, id,
	)
	if err != nil {
		return fmt.Errorf("UpdateUserEmail: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("UpdateUserEmail: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("пользователь с id=%d не найден", id)
	}

	return nil

	/* 1. Вызываем db.Exec с двумя параметрами-плейсхолдерами. Важен порядок: $1 → newEmail, $2 → id.
		Если перепутать — обновим не того или получим ошибку типа данных.
	 2. Проверяем ошибку самого запроса (сеть отвалилась, синтаксис SQL сломан, нарушение UNIQUE-ограничения на email и т.п.) — оборачиваем через %w,
	 	чтобы вызывающий код мог через errors.Is/As докопаться до исходной причины.
	 3. Получаем число затронутых строк. Теоретически RowsAffected() тоже может вернуть ошибку — ее тоже оборачиваем.
	 4. Если строк затронуто 0 — значит, WHERE-условие никого не нашло. Возвращаем доменную ошибку «не найден» (её текст совпадает с тем, что делает GetUserByID —
	 	хорошая консистентность).
	 5. Если все прошло — return nil.*/
}

// [CHANGE-CRUD] UpdateUser обновляем имя и email пользователя по ID одном запросом
/*
Оба поля обновляются одним SQL-запросом. Это не только быстрее (один round-trip до БД вместо двух), но и атомарно: либо оба поля поменялись, либо ни одно.
Если бы мы делали два отдельных UPDATE, между ними могла бы случиться ошибка или сбой, и запись оказалась бы в «полуобновлённом» состоянии.
*/
func UpdateUser(db *sql.DB, id int, name, email string) error {
	result, err := db.Exec(
		"UPDATE users SET name = $1, email = $2 WHERE id = $3",
		name, email, id,
	)
	if err != nil {
		return fmt.Errorf("UpdateUser: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("UpdateUser - RowsAffected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("пользователь с id=%d не найден", id)
	}
	return nil
}

// [CHANGE-CRUD] DeleteUser удаляет пользователя из базы данных по ID
func DeleteUser(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("DeleteUser: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("DeleteUser: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("пользователь с id=%d не найден", id)
	}
	return nil
}

// DeleteAllUsers удаляет все записи из таблицы users
// и возвращает количество удалённых строк.
// ВНИМАНИЕ: деструктивная операция, использовать с осторожностью.
func DeleteAllUsers(db *sql.DB) (int64, error) { // Возвращаем int64, потому что rowsAffected возвращает именно такой тип
	result, err := db.Exec("DELETE FROM users")
	if err != nil {
		return 0, fmt.Errorf("DeleteAllUsers: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("DeleteAllUsers - RowsAffected: %w", err)
	}
	return rowsAffected, nil
}

/*
чем опасна DeleteAllUsers в продакшене
Функция выглядит невинно — три строки кода, — но в проде она эквивалентна кнопке «уничтожить бизнес».
Основные опасности:
Случайный вызов из-за опечатки или автодополнения IDE.
Вызов не из того окружения.
Отсутствие отката.
Каскадные эффекты через FOREIGN KEY.
Блокировки и деградация.

Как защищаться? Несколько уровней, от простого к серьёзному:
Уровень 1 — не писать такую функцию вообще.
Уровень 2 — ограничить область видимости.
Уровень 3 — требовать явное подтверждение на уровне сигнатуры.
Уровень 4 — проверка окружения в рантайме.
Уровень 5 — на уровне самой БД. У пользователя, под которым приложение ходит в базу, просто не должно быть права DELETE на таблицу users без WHERE.
*/

// CountUsers возвращает количество строк в БД
func CountUsers(db *sql.DB) (int64, error) { // Если бы проект был не учебным, int64 мастхэв, для учебного можно было обойтись int
	var count int64
	err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
