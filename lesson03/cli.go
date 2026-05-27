package main

import (
	"fmt"
)

// [CHANGE-CRUD] printUserInfo выводит информацию о пользователе в консоль
func printUserInfo(u *User) {
	fmt.Printf("ID: %d\n", u.ID)
	fmt.Printf("Имя: %s\n", u.Name)
	fmt.Printf("Email: %s\n", u.Email)
	fmt.Printf("Дата создания: %v\n", u.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Println("---")
}
