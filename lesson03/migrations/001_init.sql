-- Создание таблицы пользователей
-- Миграция 001: начальная схема

CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
	name VARCHAR(100) NOT NULL,
	email VARCHAR(150) NOT NULL UNIQUE,
	created_at 	TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
); 

CREATE TABLE IF NOT EXISTS profiles (
    id         SERIAL PRIMARY KEY,
    user_id    INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    bio        TEXT,
    city       TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXIST roles (
	id SERIAL PRIMARY KEY,
	name VARCHAR(50) NOT NULL PRIMARY
);

INSERT INTO roles (name) VALUES ('user'), ('admin')
ON CONFLICT (name) DO NOTHING;

CREATE TABLE IF NOT EXISTS user_roles(
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
	PRIMARY KEY (user_id, role_id)
);

/*
SQL-миграции принято хранить в отдельных файлах по нескольким причинам. 
Во-первых, это история изменений схемы БД — каждый файл (001_init.sql, 002_add_column.sql) фиксирует конкретное изменение 
в конкретный момент времени. 
Во-вторых, SQL в Go-коде — это строки, они не подсвечиваются синтаксически, сложнее читаются и не проверяются IDE. 
В-третьих, отдельные файлы позволяют использовать специализированные инструменты (Flyway, Goose, golang-migrate),
 которые сами отслеживают, какие миграции уже применены, а какие ещё нет. 
 Наконец, разделение ответственности: DBA или бэкендер может менять схему БД, не трогая Go-код.
 */