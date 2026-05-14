# User Authentication Service

A production-ready authentication service built with Go, PostgreSQL, and JWT tokens.

## Features

- User registration with email and password
- User login with JWT tokens (access + refresh)
- Token refresh without logout
- Secure logout with token revocation
- Password validation (8+ chars, uppercase, number, special char)
- Rate limiting (10 requests/min per IP)
- Clean Architecture (Domain → Application → Infrastructure)
- Full test coverage (80%+)

## Tech Stack

- **Backend**: Go 1.21+
- **Database**: PostgreSQL 15
- **Authentication**: JWT with refresh tokens
- **Password Hashing**: bcrypt (cost 12)

## Quick Start

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 15
- Git

### Setup

1. Clone the repository
```bash
git clone <repository-url>
cd test-project
```

2. Create environment file
```bash
cp .env.example .env
```

3. Update `.env` with your database credentials
```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=auth_db
JWT_SECRET=your-32-character-secret-key-here
```

4. Install dependencies
```bash
go mod download
```

5. Run database migrations
```bash
# TODO: Add migration command
```

6. Start the server
```bash
go run src/cmd/server/main.go
```

Server will be running on `http://localhost:8080`

## API Endpoints

See [docs/API.md](docs/API.md) for detailed endpoint documentation.

### Quick Reference

- **POST /auth/register** - Register new user
- **POST /auth/login** - Login and get tokens
- **POST /auth/refresh** - Refresh access token
- **POST /auth/logout** - Logout and revoke token

## Testing

### Unit Tests
```bash
go test ./tests/unit/... -v
```

### Integration Tests
```bash
go test ./tests/integration/... -v
```

### E2E Tests
```bash
go test ./tests/e2e/... -v
```

### Coverage Report
```bash
go test -cover ./...
```

## Documentation

- [Setup Guide](docs/SETUP.md) - Detailed setup instructions
- [API Documentation](docs/API.md) - Complete API reference
- [Security Guidelines](docs/SECURITY.md) - Security best practices
- [Testing Guide](docs/TESTING.md) - Testing strategy

## Project Structure

```
test-project/
├── src/
│   ├── cmd/server/              # Application entry point
│   ├── internal/auth/           # Core auth module
│   │   ├── domain/             # Business logic & entities
│   │   ├── application/        # Use cases
│   │   └── infrastructure/     # External services
│   ├── pkg/                     # Shared packages
│   │   ├── errors/             # Error definitions
│   │   ├── response/           # Response formatting
│   │   └── config/             # Configuration
│   ├── migrations/             # Database migrations
│   └── tests/                  # Test suites
│   ├── unit/              # Unit tests
│   ├── integration/       # Integration tests
│   └── e2e/               # End-to-end tests
└── docs/                   # Documentation
```

## Contributing

1. Create a feature branch: `git checkout -b feature/your-feature`
2. Make your changes
3. Write tests
4. Commit with clear message: `git commit -am 'Add feature'`
5. Push to branch: `git push origin feature/your-feature`
6. Submit a Pull Request

## License

MIT License - see LICENSE file for details

## Status

🚀 **In Development** - Feature/001-user-authentication branch
