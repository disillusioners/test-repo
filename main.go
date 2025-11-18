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

	// Create a properly initialized User pointer
	user := &User{
		Name:  "John Doe",
		Email: "john.doe@example.com",
		Age:   30,
	}

	// Access fields on the properly initialized pointer
	fmt.Printf("User name: %s\n", user.Name)
	fmt.Printf("User email: %s\n", user.Email)
	fmt.Printf("User age: %d\n", user.Age)

	fmt.Println("Application completed successfully!")
}
