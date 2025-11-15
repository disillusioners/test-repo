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

	// Create a nil pointer - this will cause a crash
	var user *User = nil

	// Attempting to access a field on a nil pointer will panic
	fmt.Printf("User name: %s\n", user.Name)
	fmt.Printf("User email: %s\n", user.Email)
	fmt.Printf("User age: %d\n", user.Age)

	fmt.Println("Application completed successfully!")
}
