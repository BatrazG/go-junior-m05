package main

import (
	"fmt"
)

// [CHANGE-CRUD] printUserInfo выводит информацию о пользователе в консоль
func printUserInfo(u *User) {
	fmt.Printf("ID: %d", u.ID)
	fmt.Printf("Имя: %s", u.Name)
	fmt.Printf("Email: %s", u.Email)
	fmt.Printf("Дата создания: %v", u.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Println("---")
}
