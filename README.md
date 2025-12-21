# CRUD API - Go REST API Server

A simple, clean, and efficient CRUD API built with Go's standard library. This project demonstrates how to create a RESTful API for user management without external dependencies.

## Features

- ✅ **Pure Go Standard Library** - No external dependencies
- ✅ **RESTful API** - Follows REST conventions
- ✅ **In-Memory Storage** - Fast and simple data persistence
- ✅ **JSON API** - Standard JSON request/response format
- ✅ **Input Validation** - Comprehensive validation for all inputs
- ✅ **Error Handling** - Proper HTTP status codes and error messages
- ✅ **Middleware Support** - Logging, CORS, and recovery middleware
- ✅ **Thread-Safe** - Concurrent-safe storage operations
- ✅ **Comprehensive Tests** - Unit tests for all components

## Project Structure

```
crud-api/
├── cmd/
│   └── server/
│       └── main.go          # Server entry point
├── internal/
│   ├── handlers/           # HTTP handlers
│   │   ├── user.go         # User CRUD handlers
│   │   └── middleware.go   # Middleware functions
│   ├── models/             # Data models
│   │   └── user.go         # User model and validation
│   └── storage/            # Storage layer
│       └── user.go         # In-memory user storage
├── tests/                  # Test files
│   ├── models_test.go      # Model tests
│   └── storage_test.go     # Storage tests
├── go.mod                  # Go module file
└── README.md               # This file
```

## Getting Started

### Prerequisites

- Go 1.21 or later

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd crud-api
```

2. Run the server:
```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080`

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run specific test file
go test -v ./tests/storage_test.go
```

## API Endpoints

### Base URL
```
http://localhost:8080
```

### Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | API information and available endpoints |
| GET | `/health` | Health check endpoint |
| GET | `/users` | List all users |
| POST | `/users` | Create a new user |
| GET | `/users/{id}` | Get user by ID |
| PUT | `/users/{id}` | Update user by ID |
| PATCH | `/users/{id}` | Update user by ID (partial update) |
| DELETE | `/users/{id}` | Delete user by ID |

## API Usage Examples

### 1. Get API Information

```bash
curl -X GET http://localhost:8080/
```

Response:
```json
{
  "data": {
    "message": "CRUD API Server",
    "version": "1.0.0",
    "endpoints": [
      "GET /health",
      "GET /users",
      "POST /users",
      "GET /users/{id}",
      "PUT /users/{id}",
      "DELETE /users/{id}"
    ]
  }
}
```

### 2. Health Check

```bash
curl -X GET http://localhost:8080/health
```

Response:
```json
{
  "data": {
    "status": "ok",
    "message": "API is running"
  }
}
```

### 3. Create a User

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com"
  }'
```

Response:
```json
{
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

### 4. List All Users

```bash
curl -X GET http://localhost:8080/users
```

Response:
```json
{
  "data": [
    {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

### 5. Get a User by ID

```bash
curl -X GET http://localhost:8080/users/1
```

Response:
```json
{
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

### 6. Update a User

```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Smith",
    "email": "johnsmith@example.com"
  }'
```

Response:
```json
{
  "data": {
    "id": 1,
    "name": "John Smith",
    "email": "johnsmith@example.com",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:35:00Z"
  }
}
```

### 7. Partial Update a User

```bash
curl -X PATCH http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Johnny Smith"
  }'
```

### 8. Delete a User

```bash
curl -X DELETE http://localhost:8080/users/1
```

Response: `204 No Content`

## Request/Response Format

### Success Response Format

```json
{
  "data": <response_data>
}
```

### Error Response Format

```json
{
  "error": "error_message"
}
```

## Data Model

### User Model

```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### Validation Rules

- **Name**: Required, 2-100 characters
- **Email**: Required, 5-255 characters, must contain '@'
- **ID**: Auto-generated integer
- **Timestamps**: Automatically managed

## HTTP Status Codes

| Status Code | Description |
|-------------|-------------|
| 200 | OK - Request successful |
| 201 | Created - Resource created successfully |
| 204 | No Content - Resource deleted successfully |
| 400 | Bad Request - Invalid input data |
| 404 | Not Found - Resource not found |
| 405 | Method Not Allowed - HTTP method not supported |
| 409 | Conflict - Resource already exists |
| 415 | Unsupported Media Type - Invalid Content-Type |
| 500 | Internal Server Error - Server error |

## Error Examples

### Validation Error (400)
```json
{
  "error": "Validation error: name is required"
}
```

### Not Found Error (404)
```json
{
  "error": "User with id 999 not found"
}
```

### Conflict Error (409)
```json
{
  "error": "Failed to create user: user with email john@example.com already exists"
}
```

## Development

### Building

```bash
# Build for current platform
go build -o bin/server cmd/server/main.go

# Build for multiple platforms
GOOS=linux GOARCH=amd64 go build -o bin/server-linux-amd64 cmd/server/main.go
GOOS=windows GOARCH=amd64 go build -o bin/server-windows-amd64.exe cmd/server/main.go
GOOS=darwin GOARCH=amd64 go build -o bin/server-darwin-amd64 cmd/server/main.go
```

### Running the Server

```bash
# Run directly
go run cmd/server/main.go

# Run with custom port
PORT=9090 go run cmd/server/main.go

# Run in production mode
go run -ldflags="-s -w" cmd/server/main.go
```

### Code Quality

```bash
# Format code
go fmt ./...

# Vet code
go vet ./...

# Run staticcheck (if installed)
staticcheck ./...
```

## Architecture

The project follows a clean architecture pattern with clear separation of concerns:

- **Models**: Define data structures and validation logic
- **Storage**: Handles data persistence operations
- **Handlers**: Process HTTP requests and responses
- **Middleware**: Provides cross-cutting concerns like logging and CORS

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- Built with Go's standard library
- Inspired by clean architecture principles
- Simple, maintainable, and performant design