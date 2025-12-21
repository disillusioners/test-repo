package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"crud-api/internal/handlers"
	"crud-api/internal/storage"
)

func main() {
	// Initialize storage
	userStorage := storage.NewMemoryUserStorage()

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userStorage)

	// Set up routes
	mux := http.NewServeMux()

	// User routes
	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.RecoveryMiddleware(
				handlers.CORSMiddleware(
					handlers.LoggerMiddleware(userHandler.ListUsers),
				),
			)(w, r)
		case http.MethodPost:
			handlers.RecoveryMiddleware(
				handlers.CORSMiddleware(
					handlers.JSONMiddleware(
						handlers.LoggerMiddleware(userHandler.CreateUser),
					),
				),
			)(w, r)
		default:
			handlers.SendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})

	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		// Extract ID from path
		path := strings.TrimPrefix(r.URL.Path, "/users/")
		if path == "" {
			handlers.SendErrorResponse(w, http.StatusBadRequest, "User ID is required")
			return
		}

		// Update the URL path so the handler can extract the ID
		r.URL.Path = "/users/" + path

		// Route to appropriate handler based on method
		switch r.Method {
		case http.MethodGet:
			handlers.RecoveryMiddleware(
				handlers.CORSMiddleware(
					handlers.LoggerMiddleware(userHandler.GetUser),
				),
			)(w, r)
		case http.MethodPut, http.MethodPatch:
			handlers.RecoveryMiddleware(
				handlers.CORSMiddleware(
					handlers.JSONMiddleware(
						handlers.LoggerMiddleware(userHandler.UpdateUser),
					),
				),
			)(w, r)
		case http.MethodDelete:
			handlers.RecoveryMiddleware(
				handlers.CORSMiddleware(
					handlers.LoggerMiddleware(userHandler.DeleteUser),
				),
			)(w, r)
		default:
			handlers.SendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})

	// Health check endpoint
	mux.HandleFunc("/health", 
		handlers.RecoveryMiddleware(
			handlers.CORSMiddleware(
				handlers.LoggerMiddleware(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodGet {
						handlers.SendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
						return
					}
					handlers.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
						"status":  "ok",
						"message": "API is running",
					})
				}),
			),
		),
	)

	// Root endpoint
	mux.HandleFunc("/", 
		handlers.RecoveryMiddleware(
			handlers.CORSMiddleware(
				handlers.LoggerMiddleware(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodGet {
						handlers.SendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
						return
					}
					handlers.SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
						"message": "CRUD API Server",
						"version": "1.0.0",
						"endpoints": []string{
							"GET /health",
							"GET /users",
							"POST /users",
							"GET /users/{id}",
							"PUT /users/{id}",
						"DELETE /users/{id}",
						},
					})
				}),
			),
		),
	)

	// Server configuration
	port := ":8080"
	server := &http.Server{
		Addr:    port,
		Handler: mux,
	}

	fmt.Printf("Starting CRUD API server on port %s\n", port)
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /           - API information")
	fmt.Println("  GET  /health     - Health check")
	fmt.Println("  GET  /users      - List all users")
	fmt.Println("  POST /users      - Create a new user")
	fmt.Println("  GET  /users/{id} - Get user by ID")
	fmt.Println("  PUT  /users/{id} - Update user by ID")
	fmt.Println("  DELETE /users/{id} - Delete user by ID")
	fmt.Println()
	fmt.Println("Example usage:")
	fmt.Println("  curl -X GET http://localhost:8080/health")
	fmt.Println("  curl -X GET http://localhost:8080/users")
	fmt.Println("  curl -X POST http://localhost:8080/users -H 'Content-Type: application/json' -d '{"name":"John Doe","email":"john@example.com"}'")

	log.Fatal(server.ListenAndServe())
}