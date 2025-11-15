# Simple Go API - Modular Hexagonal Architecture

A REST API with Users and Offers contexts using PostgreSQL and Gin framework.

## Project Structure

```
├── main.go                    # Entry point
├── go.mod                      # Go module definition
├── .env                        # Environment variables
├── config/
│   ├── database.go            # Database setup and connection
│   └── router.go              # Register all routes
├── user/
│   ├── entity.go              # User struct
│   ├── repository.go          # User database operations
│   ├── service.go             # User business logic
│   └── handler.go             # User HTTP handlers
└── offer/
    ├── entity.go              # Offer struct
    ├── repository.go          # Offer database operations
    ├── service.go             # Offer business logic
    └── handler.go             # Offer HTTP handlers
```

## Prerequisites

- Go 1.21+
- PostgreSQL 12+ running locally
- Port 5432 available

## Setup

### 1. Create PostgreSQL Database

Make sure PostgreSQL is running and create the database:

```bash
createdb postgres
```

### 2. Configure Environment Variables

Edit `.env` file with your PostgreSQL credentials:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=admin
DB_NAME=postgres
```

### 3. Install Dependencies

```bash
go mod tidy
```

### 4. Run the Application

The application will automatically load environment variables from the `.env` file:

```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Users
- `POST /users` - Create a user
- `GET /users` - Get all users
- `GET /users/:id` - Get user by ID
- `PUT /users/:id` - Update user
- `DELETE /users/:id` - Delete user

### Offers
- `POST /offers` - Create an offer
- `GET /offers` - Get all offers
- `GET /offers/:id` - Get offer by ID
- `GET /users/:id/offers` - Get user's offers
- `PUT /offers/:id` - Update offer
- `DELETE /offers/:id` - Delete offer

### Health Check
- `GET /health` - Health check endpoint

## Example Requests

### Create a User
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alice",
    "email": "alice@example.com"
  }'
```

### Create an Offer
```bash
curl -X POST http://localhost:8080/offers \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Laptop",
    "description": "MacBook Pro",
    "price": 1200.50,
    "user_id": 1
  }'
```

### Get All Users
```bash
curl http://localhost:8080/users
```

### Get User's Offers
```bash
curl http://localhost:8080/users/1/offers
```

## Architecture

The project follows **Hexagonal Architecture** with:

- **Domain Layer** (`entity.go`) - Core business models
- **Application Layer** (`service.go`) - Business logic and validation
- **Infrastructure Layer** (`repository.go`, `handler.go`) - Database and HTTP interface

Each context (User/Offer) is completely isolated and modular.
