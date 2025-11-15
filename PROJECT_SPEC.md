# Simple Go API - Modular Hexagonal Architecture

## Project Goal
Build a REST API with **Users** and **Offers** where each context has its own folder with complete hexagonal architecture.

## Project Structure
```
/
├── main.go                    # Entry point
├── go.mod
├── .env                       # Environment variables
├── config/
│   ├── database.go           # Database setup and connection
│   └── router.go             # Register all routes
├── user/
│   ├── entity.go             # User struct
│   ├── repository.go         # User database operations
│   ├── service.go            # User business logic
│   └── handler.go            # User HTTP handlers
├── offer/
│   ├── entity.go             # Offer struct
│   ├── repository.go         # Offer database operations
│   ├── service.go            # Offer business logic
│   └── handler.go            # Offer HTTP handlers
└── database.db               # SQLite file (auto-created)
```

## Dependencies
```bash
go mod init myapp
go get github.com/gin-gonic/gin
go get github.com/lib/pq
go get github.com/joho/godotenv
```

## Database Setup (`config/database.go`)

**Purpose:** Initialize database connection and create tables

**Requirements:**
- Function `InitDB()` that:
  - Reads connection variables from environment (.env file)
  - Opens PostgreSQL connection
  - Creates `users` table if not exists
  - Creates `offers` table if not exists
  - Returns `*sql.DB` connection

**Environment Variables:**
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=admin
DB_NAME=postgres
```

**Tables:**
```sql
users:
- id SERIAL PRIMARY KEY
- name TEXT NOT NULL
- email TEXT NOT NULL UNIQUE
- created_at TEXT NOT NULL

offers:
- id SERIAL PRIMARY KEY
- title TEXT NOT NULL
- description TEXT
- price NUMERIC NOT NULL
- user_id INTEGER NOT NULL
- created_at TEXT NOT NULL
- FOREIGN KEY (user_id) REFERENCES users(id)
```

## User Context (`user/` folder)

### `user/entity.go`
**Purpose:** Define User struct

**Requirements:**
```go
type User struct {
    ID        int    `json:"id"`
    Name      string `json:"name"`
    Email     string `json:"email"`
    CreatedAt string `json:"created_at"`
}
```

### `user/repository.go`
**Purpose:** Database operations for users

**Requirements:**
- Create `Repository` struct with `*sql.DB` field
- Constructor: `NewRepository(db *sql.DB) *Repository`
- Methods:
  - `Create(name, email string) (*User, error)` - INSERT user
  - `GetByID(id int) (*User, error)` - SELECT user by id
  - `GetAll() ([]User, error)` - SELECT all users
  - `Update(id int, name, email string) (*User, error)` - UPDATE user
  - `Delete(id int) error` - DELETE user

### `user/service.go`
**Purpose:** Business logic and validation

**Requirements:**
- Create `Service` struct with `*Repository` field
- Constructor: `NewService(repo *Repository) *Service`
- Methods (same names as repository):
  - `Create` - Validate name/email not empty, email contains @
  - `GetByID` - Pass through
  - `GetAll` - Pass through
  - `Update` - Validate name/email
  - `Delete` - Pass through

### `user/handler.go`
**Purpose:** HTTP handlers

**Requirements:**
- Create `Handler` struct with `*Service` field
- Constructor: `NewHandler(service *Service) *Handler`
- Methods:
  - `Create(c *gin.Context)` - POST /users
  - `GetByID(c *gin.Context)` - GET /users/:id
  - `GetAll(c *gin.Context)` - GET /users
  - `Update(c *gin.Context)` - PUT /users/:id
  - `Delete(c *gin.Context)` - DELETE /users/:id

**Response Codes:**
- 201 Created (on create)
- 200 OK (on success)
- 400 Bad Request (validation errors)
- 404 Not Found (when user doesn't exist)
- 500 Internal Server Error (database errors)

## Offer Context (`offer/` folder)

### `offer/entity.go`
**Purpose:** Define Offer struct

**Requirements:**
```go
type Offer struct {
    ID          int     `json:"id"`
    Title       string  `json:"title"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
    UserID      int     `json:"user_id"`
    CreatedAt   string  `json:"created_at"`
}
```

### `offer/repository.go`
**Purpose:** Database operations for offers

**Requirements:**
- Create `Repository` struct with `*sql.DB` field
- Constructor: `NewRepository(db *sql.DB) *Repository`
- Methods:
  - `Create(title, description string, price float64, userID int) (*Offer, error)`
  - `GetByID(id int) (*Offer, error)`
  - `GetAll() ([]Offer, error)`
  - `GetByUserID(userID int) ([]Offer, error)` - Get all offers by user
  - `Update(id int, title, description string, price float64) (*Offer, error)`
  - `Delete(id int) error`

### `offer/service.go`
**Purpose:** Business logic and validation

**Requirements:**
- Create `Service` struct with:
  - `offerRepo *offer.Repository` field
  - `userRepo *user.Repository` field (to check if user exists)
- Constructor: `NewService(offerRepo *offer.Repository, userRepo *user.Repository) *Service`
- Methods:
  - `Create` - Validate: title not empty, price > 0, user exists
  - `GetByID` - Pass through
  - `GetAll` - Pass through
  - `GetByUserID` - Pass through
  - `Update` - Validate: title not empty, price > 0
  - `Delete` - Pass through

### `offer/handler.go`
**Purpose:** HTTP handlers

**Requirements:**
- Create `Handler` struct with `*Service` field
- Constructor: `NewHandler(service *Service) *Handler`
- Methods:
  - `Create(c *gin.Context)` - POST /offers
  - `GetByID(c *gin.Context)` - GET /offers/:id
  - `GetAll(c *gin.Context)` - GET /offers
  - `GetByUserID(c *gin.Context)` - GET /users/:id/offers
  - `Update(c *gin.Context)` - PUT /offers/:id
  - `Delete(c *gin.Context)` - DELETE /offers/:id

**Response Codes:** Same as user handlers

## Router Setup (`config/router.go`)

**Purpose:** Register all routes in one place

**Requirements:**
- Function `SetupRouter(userHandler *user.Handler, offerHandler *offer.Handler) *gin.Engine`
- Create Gin router with `gin.Default()`
- Register user routes:
  ```
  POST   /users
  GET    /users
  GET    /users/:id
  PUT    /users/:id
  DELETE /users/:id
  ```
- Register offer routes:
  ```
  POST   /offers
  GET    /offers
  GET    /offers/:id
  PUT    /offers/:id
  DELETE /offers/:id
  GET    /users/:id/offers  (bonus: get user's offers)
  ```
- Add health check: `GET /health` returns `{"status": "ok"}`

## Main Application (`main.go`)

**Purpose:** Wire everything and start server

**Requirements:**
1. Load environment variables from `.env` file using `godotenv`
2. Initialize database with `config.InitDB()`
3. Create user components:
   - `userRepo := user.NewRepository(db)`
   - `userService := user.NewService(userRepo)`
   - `userHandler := user.NewHandler(userService)`
4. Create offer components:
   - `offerRepo := offer.NewRepository(db)`
   - `offerService := offer.NewService(offerRepo, userRepo)` (note: needs userRepo)
   - `offerHandler := offer.NewHandler(offerService)`
5. Setup router with `config.SetupRouter(userHandler, offerHandler)`
6. Start server on port 8080 (or from environment variable PORT)

## API Examples

### User Endpoints

```bash
# Create user
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com"}'

# Get all users
curl http://localhost:8080/users

# Get user by ID
curl http://localhost:8080/users/1

# Update user
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","email":"alice.new@example.com"}'

# Delete user
curl -X DELETE http://localhost:8080/users/1
```

### Offer Endpoints

```bash
# Create offer
curl -X POST http://localhost:8080/offers \
  -H "Content-Type: application/json" \
  -d '{"title":"Laptop","description":"MacBook Pro","price":1200,"user_id":1}'

# Get all offers
curl http://localhost:8080/offers

# Get offer by ID
curl http://localhost:8080/offers/1

# Get offers by user
curl http://localhost:8080/users/1/offers

# Update offer
curl -X PUT http://localhost:8080/offers/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Laptop Sale","description":"MacBook Pro","price":1000}'

# Delete offer
curl -X DELETE http://localhost:8080/offers/1
```