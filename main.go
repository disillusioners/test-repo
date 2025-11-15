package main

import (
	"fmt"
)

type User struct {
	Name  string
	Email string
	Age   int
}

func main() {
	fmt.Println("Starting application...")

	// Properly instantiate a User to avoid nil pointer dereference
	user := &User{
		Name:  "Default Name",
		Email: "default@example.com",
		Age:   0,
	}

	fmt.Printf("User name: %s\n", user.Name)
	fmt.Printf("User email: %s\n", user.Email)
	fmt.Printf("User age: %d\n", user.Age)

	fmt.Println("Application completed successfully!")
}
