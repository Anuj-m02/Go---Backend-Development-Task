# User API with DOB and Calculated Age

A RESTful API built with Go (GoFiber) to manage users with their date of birth. The API calculates and returns a user's age dynamically when fetching user details.

## 🚀 Features

- ✅ CRUD operations for users
- ✅ Dynamic age calculation from date of birth
- ✅ Input validation using `go-playground/validator`
- ✅ Structured logging with Uber Zap
- ✅ Request ID middleware
- ✅ Request duration logging
- ✅ Pagination support for listing users
- ✅ Docker support
- ✅ Unit tests for age calculation

## 📋 Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Docker and Docker Compose (optional, for containerized setup)

## 🛠️ Tech Stack

- **Framework**: [GoFiber](https://gofiber.io/)
- **Database**: PostgreSQL
- **ORM/Query Builder**: SQLC
- **Logging**: [Uber Zap](https://github.com/uber-go/zap)
- **Validation**: [go-playground/validator](https://github.com/go-playground/validator)

## 📁 Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go
├── config/
│   └── config.go
├── db/
│   ├── migrations/
│   │   ├── 001_create_users_table.up.sql
│   │   └── 001_create_users_table.down.sql
│   ├── queries/
│   │   └── users.sql
│   └── sqlc.yaml
├── internal/
│   ├── handler/
│   │   └── user_handler.go
│   ├── repository/
│   │   └── user_repository.go
│   ├── service/
│   │   ├── user_service.go
│   │   └── user_service_test.go
│   ├── routes/
│   │   └── routes.go
│   ├── middleware/
│   │   ├── request_id.go
│   │   └── request_logger.go
│   ├── models/
│   │   └── user.go
│   └── logger/
│       └── logger.go
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

## 🗄️ Database Schema

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## 🔧 Setup Instructions

### Option 1: Using Docker (Recommended)

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd user-api
   ```

2. **Start the services**
   ```bash
   docker-compose up -d
   ```

   This will:
   - Start PostgreSQL database
   - Run database migrations
   - Start the API server on port 8080

3. **Check if services are running**
   ```bash
   docker-compose ps
   ```

### Option 2: Local Development

1. **Install dependencies**
   ```bash
   go mod download
   ```

2. **Set up PostgreSQL database**
   ```bash
   # Create database
   createdb userdb
   
   # Run migrations
   psql -d userdb -f db/migrations/001_create_users_table.up.sql
   ```

3. **Configure environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your database credentials
   ```

4. **Run the server**
   ```bash
   go run cmd/server/main.go
   ```

## 📡 API Endpoints

### Base URL
```
http://localhost:8080
```

### Create User
**POST** `/users`

**Request:**
```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

**Response:** `201 Created`
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User by ID
**GET** `/users/:id`

**Response:** `200 OK`
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 34
}
```

### Update User
**PUT** `/users/:id`

**Request:**
```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

**Response:** `200 OK`
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User
**DELETE** `/users/:id`

**Response:** `204 No Content`

### List All Users
**GET** `/users`

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Items per page (default: 10, max: 100)

**Response:** `200 OK`
```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 34
  }
]
```

**With Pagination:**
```json
{
  "users": [
    {
      "id": 1,
      "name": "Alice",
      "dob": "1990-05-10",
      "age": 34
    }
  ],
  "page": 1,
  "page_size": 10,
  "total": 1,
  "total_pages": 1
}
```

### Health Check
**GET** `/health`

**Response:** `200 OK`
```json
{
  "status": "ok"
}
```

## 🧪 Testing

### Run Unit Tests
```bash
go test ./internal/service/...
```

### Run All Tests
```bash
go test ./...
```

### Run Tests with Coverage
```bash
go test -cover ./...
```

## 🐳 Docker Commands

### Build and start services
```bash
docker-compose up -d
```

### View logs
```bash
docker-compose logs -f app
```

### Stop services
```bash
docker-compose down
```

### Stop services and remove volumes
```bash
docker-compose down -v
```

### Rebuild and restart
```bash
docker-compose up -d --build
```

## 📝 Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `postgres` |
| `DB_NAME` | Database name | `userdb` |
| `DB_SSLMODE` | SSL mode | `disable` |
| `PORT` | Server port | `8080` |
| `ENV` | Environment (development/production) | `development` |

## 🔍 Middleware

### Request ID
- Automatically generates a unique request ID for each request
- Adds `X-Request-ID` header to responses
- Available in logs via `request_id` field

### Request Logger
- Logs all HTTP requests with:
  - Method
  - Path
  - Status code
  - Duration
  - Request ID

## 📊 Age Calculation

The age is calculated dynamically using Go's `time` package. The calculation:
1. Computes the difference in years between the current date and date of birth
2. Adjusts if the birthday hasn't occurred this year yet

Example:
- DOB: `1990-05-10`
- Current date: `2024-12-15`
- Age: `34` (birthday has passed this year)

## 🚦 Error Handling

The API returns appropriate HTTP status codes:
- `200 OK` - Successful GET/PUT request
- `201 Created` - Successful POST request
- `204 No Content` - Successful DELETE request
- `400 Bad Request` - Invalid input/validation error
- `404 Not Found` - User not found
- `500 Internal Server Error` - Server error

## 📦 Building for Production

```bash
# Build binary
go build -o server ./cmd/server

# Run binary
./server
```

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License.

## 👤 Author

Anuj Singh

---

**Note**: Make sure to run database migrations before starting the server. The migrations are automatically run when using Docker Compose.

