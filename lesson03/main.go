package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func main() {
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	dbname := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=localhost port=5432 user=%s password=%s dbname=%s sslmode=disable", user, pass, dbname)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Ошибка sql.Open: %v", err)
	}
	defer db.Close()

	db.SetMaxIdleConns(10)
	db.SetConnMaxIdleTime(3 * time.Second)

	if err = db.Ping(); err != nil {
		log.Fatal("Ошибка подключения: ", err)
	}

	fmt.Println("Successfully connected to database: ", dbname)

	// Демо CRUD операций
	// Создание нового пользователя
	newID, err := CreateUser(db, "Bat", "bat@bb.ru")
	if err != nil {
		log.Printf("Ошибка создания пользователя: %v", err)
	} else {
		fmt.Printf("Создан пользователь с id=%d\n", newID)
	}

	// Читаем созданного пользователя по ID
	u, err := GetUserByID(db, newID)
	if err != nil {
		log.Printf("Ошибка получения пользователя: %v", err)
	} else {
		fmt.Printf("Найден пользователь: %+v\n", u)
	}

	// Проверяем обработку несуществующего пользователя
	_, err = GetUserByID(db, 99999)
	if err != nil {
		fmt.Println("Ожидаемая ошибка:", err)
	}

	// Читаем всех пользователей
	users, err := GetAllUsers(db)
	if err != nil {
		log.Fatalf("Ошибка получения списка пользователей: %v", err)
	}
	fmt.Printf("Всего пользователей в таблице: %d\n", len(users))
	for _, usr := range users {
		fmt.Printf("  -- [%d] %s (%s)\n", usr.ID, usr.Name, usr.Email)
	}

	// [CHANGE-CRUD] Проверка поиска по email
	foundUser, err := GetUserByEmail(db, "notexist@example.com")
	if err != nil {
		fmt.Println("Ошибка: ", err)
	} else {
		printUserInfo(foundUser)
	}

	// [CHANGE_CRUD]
	_, err = CreateUser(db, "Mair", "mair@mail.ru")
	if err != nil {
		fmt.Println("Ошибка создания нового пользователя: ", err)
	}

	users, err = GetAllUsers(db)
	if err != nil {
		log.Fatalf("Ошибка получения списка пользователей: %v", err)
	}
	for _, u := range users {
		printUserInfo(&u)
	}

	// [CHANGE-CRUD] Проверка граничного случая: поиск по несуществующему ID
	fmt.Println("=== Проверка граничных случаев ===")
	_, errNotFound := GetUserByID(db, -1)
	if errNotFound != nil {
		fmt.Println("✓ Граничный случай обработан:", errNotFound)
	} else {
		fmt.Println("✗ Ошибка: граничный случай не обработан!")
	}

	// [CHANGE-CRUD] Проверка поиска по префиксу
	matched, err := GetUsersByNamePrefix(db, "B")
	fmt.Printf("Найдено по префиксу 'B': %d пользователей\n", len(matched))

	fmt.Println("Количество пользователей: ")
	count, err := CountUsers(db)
	if err != nil {
		fmt.Println("Ошибка подсчета пользователей: ", err)
	} else {
		fmt.Println(count)
	}

	// [CHANGE-CRUD] Проверка обновления email
	err = UpdateUserEmail(db, 1, "bat555_new@example.com")
	if err != nil {
		fmt.Println("Ошибка обновления:", err)
	} else {
		fmt.Println("Email успешно обновлён")
	}

	// [CHANGE-CRUD] Проверка удаления пользователя
	err = DeleteUser(db, 1)
	if err != nil {
		fmt.Println("Ошибка удаления:", err)
	} else {
		fmt.Println("Пользователь удален")
	}

	// Повторная попытка удалить того же пользователя
	err = DeleteUser(db, 1)
	fmt.Println("Повторное удаление:", err)

	// Убедиться, что пользователь действительно удален
	_, err = GetUserByID(db, 1)
	fmt.Println("Поиск после удаления:", err)

	// [CHANGE-TX] демонстрация транзацкций
	fmt.Println("\n===Демо транзацкций===")
	if err := setupAccounts(db); err != nil {
		log.Fatalf("setupAccounts: %v", err)
	}

	// Успешный перевод: 200 от Arina (id = 1) k Vova (id = 2)
	if err := Transfer(db, 1, 2, 200); err != nil {
		fmt.Println("Ошибка перевода: ", err)
	} else {
		fmt.Println("Перевод 200 успешно выполнен")
	}
	printAccounts(db)

	// Неуспешный: пытаемся перевести больше, чем есть на счете
	// CHECK (balance >= 0) заставитбазу вернуть ошибку - транзакция отменится
	if err := Transfer(db, 1, 2, 55555555); err != nil {
		fmt.Println("Ожидаемая ошибка перевода: ", err)
	}
	printAccounts(db)

	// [CHANGE-TX] Проверка регистрации с профилем
	fmt.Println("\n=== Регистрация пользователя с профилем ===")
	regID, err := RegisterUser(db, "Charlie", "charlie@ex.com", "Go developer", "Moscow")
	if err != nil {
		fmt.Println("Ошибка регистрации:", err)
	} else {
		fmt.Printf("Зарегистрирован пользователь id=%d\n", regID)
	}

	// Проверка отката: пробуем создать ещё одного с тем же email — UNIQUE упадёт,
	// user НЕ должен быть создан (проверим это через GetUserByEmail)
	_, err = RegisterUser(db, "Charlie2", "charlie@ex.com", "дубликат", "Spb")
	if err != nil {
		fmt.Println("Ожидаемая ошибка (дубликат email):", err)
	}

	// =====================================================================
	// НЕГАТИВНЫЕ ТЕСТЫ для RegisterUserWithRole
	// =====================================================================
	fmt.Println("\n=== Негативные тесты: RegisterUserWithRole ===")

	// 4) Несуществующая роль — FK на roles должен отклонить вставку,
	//    а транзакция внутри RegisterUserWithRole — откатиться целиком,
	//    то есть пользователь тоже НЕ должен появиться в users.
	_, err = RegisterUserWithRole(db, "GhostRoleUser", "ghostrole@ex.com", "ghost bio", "Nowhere", "no_such_role")
	if err == nil {
		log.Println("✗ Ожидали ошибку для несуществующей роли, но её не было")
	} else {
		fmt.Println("✓ Несуществующая роль отклонена:", err)

		// Проверяем, что транзакция откатилась: пользователя с этим email быть не должно.
		var cnt int
		if qerr := db.QueryRow(
			`SELECT COUNT(*) FROM users WHERE email = $1`,
			"ghostrole@ex.com",
		).Scan(&cnt); qerr != nil {
			log.Println("проверка отката не удалась:", qerr)
		} else if cnt != 0 {
			log.Printf("✗ Транзакция НЕ откатилась: найдено %d записей с email ghostrole@ex.com", cnt)
		} else {
			fmt.Println("✓ Транзакция корректно откатилась — пользователь не создан")
		}
	}

	// 5) Дубликат email при регистрации с ролью — должен сработать UNIQUE
	//    на users.email, и снова — никакой «полузаписи» в роли быть не должно.
	_, err = RegisterUserWithRole(db, "DupRoleUser", "charlie@ex.com", "dup bio", "Moscow", "admin")
	if err == nil {
		log.Println("✗ Ожидали ошибку дубликата email при регистрации с ролью")
	} else {
		fmt.Println("✓ Дубликат email при регистрации с ролью отклонён:", err)
	}

	// 6) Пустое имя/email — если в RegisterUserWithRole есть валидация,
	//    она должна сработать ДО открытия транзакции.
	_, err = RegisterUserWithRole(db, "", "", "", "", "admin")
	if err == nil {
		log.Println("✗ Ожидали ошибку валидации для пустых полей")
	} else {
		fmt.Println("✓ Пустые поля отклонены:", err)
	}

}
