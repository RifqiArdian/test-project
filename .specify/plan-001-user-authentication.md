# Rencana Implementasi: User Authentication

## Fase-Fase Implementasi

### Fase 1: Setup & Database (Task 1-3)
- [ ] Task 1: Setup project structure (Clean Architecture)
- [ ] Task 2: Konfigurasi PostgreSQL connection
- [ ] Task 3: Migration: Create users dan refresh_tokens table

### Fase 2: Domain Layer (Task 4-7)
- [ ] Task 4: User Entity dan Value Objects
- [ ] Task 5: RefreshToken Entity
- [ ] Task 6: Password Hasher interface
- [ ] Task 7: JWT Token Manager interface

### Fase 3: Application Layer (Task 8-11)
- [ ] Task 8: RegisterUserUseCase
- [ ] Task 9: LoginUserUseCase
- [ ] Task 10: RefreshTokenUseCase
- [ ] Task 11: LogoutUserUseCase

### Fase 4: Infrastructure Layer (Task 12-15)
- [ ] Task 12: BcryptPasswordHasher implementation
- [ ] Task 13: JWTTokenManager implementation
- [ ] Task 14: PostgreSQL UserRepository
- [ ] Task 15: PostgreSQL RefreshTokenRepository

### Fase 5: API Handlers (Task 16-19)
- [ ] Task 16: Register endpoint handler
- [ ] Task 17: Login endpoint handler
- [ ] Task 18: Refresh endpoint handler
- [ ] Task 19: Logout endpoint handler

### Fase 6: Middleware & Validation (Task 20-22)
- [ ] Task 20: Request validation middleware
- [ ] Task 21: Rate limiting middleware
- [ ] Task 22: JWT authentication middleware

### Fase 7: Testing (Task 23-26)
- [ ] Task 23: Domain layer unit tests
- [ ] Task 24: Use case unit tests
- [ ] Task 25: Integration tests
- [ ] Task 26: API endpoint tests

### Fase 8: Documentation (Task 27-28)
- [ ] Task 27: OpenAPI/Swagger documentation
- [ ] Task 28: API usage examples dan README

---

## Detail Task Breakdown

### Task 1: Setup Project Structure
**Objective**: Membuat struktur folder Clean Architecture

**Deliverable**:
```
cmd/
├── server/
│   └── main.go

internal/
├── auth/
│   ├── domain/
│   │   ├── entities.go
│   │   ├── repositories.go
│   │   └── services.go
│   ├── application/
│   │   ├── usecases/
│   │   │   ├── register.go
│   │   │   ├── login.go
│   │   │   ├── refresh.go
│   │   │   └── logout.go
│   │   └── dto/
│   │       └── auth_dto.go
│   └── infrastructure/
│       ├── repository/
│       │   ├── user_repository.go
│       │   └── refresh_token_repository.go
│       ├── crypto/
│       │   ├── password_hasher.go
│       │   └── jwt_manager.go
│       └── api/
│           ├── handlers/
│           │   ├── register_handler.go
│           │   ├── login_handler.go
│           │   ├── refresh_handler.go
│           │   └── logout_handler.go
│           └── middlewares/
│               ├── validation.go
│               ├── rate_limit.go
│               └── jwt_auth.go

pkg/
├── errors/
├── response/
└── config/

migrations/
├── 001_create_users_table.sql
└── 002_create_refresh_tokens_table.sql

tests/
├── unit/
├── integration/
└── e2e/

docs/
└── swagger.yaml
```

**Estimation**: 1-2 jam

---

### Task 2: Konfigurasi PostgreSQL Connection
**Objective**: Setup database connection dengan migration support

**Deliverable**:
- Database config (host, port, user, password dari env)
- Connection pool configuration
- Migration runner setup
- Error handling untuk connection

**Estimation**: 1 jam

---

### Task 3: Migration - Create Users & Refresh Tokens Table
**Objective**: Membuat schema database

**SQL Migration**:
```sql
-- 001_create_users_table.sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255),
    phone_number VARCHAR(20),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);

-- 002_create_refresh_tokens_table.sql
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
```

**Estimation**: 30 menit

---

### Task 4-7: Domain Layer
**Objective**: Define domain models dan interfaces

**Files**:
- `domain/entities.go` - User, RefreshToken structs
- `domain/repositories.go` - Repository interfaces
- `domain/services.go` - PasswordHasher, TokenManager interfaces

**Estimation**: 1 jam

---

### Task 8-11: Use Cases (Application Layer)
**Objective**: Business logic untuk setiap use case

**RegisterUserUseCase**:
- Input: email, password, fullName, phoneNumber
- Validasi: Email format, password strength
- Process: Hash password, save ke DB
- Output: User ID, email

**LoginUserUseCase**:
- Input: email, password
- Validasi: User exists, password match
- Process: Generate JWT tokens, save refresh token
- Output: accessToken, refreshToken

**RefreshTokenUseCase**:
- Input: refreshToken
- Validasi: Token valid & not expired
- Process: Generate new access token
- Output: newAccessToken

**LogoutUserUseCase**:
- Input: refreshToken
- Process: Delete refresh token dari DB
- Output: success status

**Estimation**: 2-3 jam

---

### Task 12-15: Infrastructure Layer
**Objective**: Implementasi konkret untuk repositories dan services

**BcryptPasswordHasher**:
- Hash password dengan cost 12
- Verify password against hash

**JWTTokenManager**:
- Generate access token (15 menit)
- Generate refresh token (7 hari)
- Verify dan decode token
- Handle token claims

**PostgreSQL Repositories**:
- UserRepository: Create, GetByEmail, GetByID
- RefreshTokenRepository: Create, GetByToken, DeleteByUserID, DeleteByToken

**Estimation**: 2-3 jam

---

### Task 16-19: API Handlers
**Objective**: HTTP endpoints untuk auth

Setiap handler:
- Parse request
- Call use case
- Format response
- Handle errors

**Estimation**: 1-2 jam

---

### Task 20-22: Middleware
**Objective**: Request validation, rate limiting, JWT verification

**RequestValidation**: Validate request body terhadap schema

**RateLimiter**: 
- 10 requests/menit per IP
- Use in-memory store atau Redis

**JWTAuth**: Verify token di header Authorization

**Estimation**: 1-2 jam

---

### Task 23-26: Testing
**Objective**: Unit, integration, dan E2E tests

**Coverage Target**: 80%+

Files:
- `tests/unit/usecases_test.go`
- `tests/unit/entities_test.go`
- `tests/integration/repositories_test.go`
- `tests/e2e/api_test.go`

**Estimation**: 3-4 jam

---

### Task 27-28: Documentation
**Objective**: API documentation dan usage guide

**Deliverable**:
- OpenAPI/Swagger spec
- README dengan examples
- Environment variables guide

**Estimation**: 1 jam

---

## Total Estimation
- Setup & Database: 2.5 jam
- Domain Layer: 1 jam
- Application Layer: 2.5 jam
- Infrastructure: 2.5 jam
- API Handlers: 1.5 jam
- Middleware: 1.5 jam
- Testing: 4 jam
- Documentation: 1 jam

**Total: ~17 jam**

---

## Dependencies & Prerequisites

### Go Libraries
```
github.com/golang-jwt/jwt/v5
github.com/lib/pq
golang.org/x/crypto/bcrypt
github.com/google/uuid
github.com/go-playground/validator/v10
github.com/gorilla/mux (or chi for routing)
```

### External Services
- PostgreSQL 15
- Redis (optional untuk rate limiting)

### Environment Variables
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=auth_db
JWT_SECRET=your-secret-key
JWT_ACCESS_DURATION=15m
JWT_REFRESH_DURATION=168h
RATE_LIMIT_REQ_PER_MIN=10
```

---

## Success Criteria

✅ Semua 28 tasks selesai
✅ 80%+ test coverage
✅ API sesuai specification
✅ Rate limiting berfungsi
✅ Password validation ketat
✅ JWT tokens valid
✅ Error handling konsisten
✅ OpenAPI documentation complete
✅ Code reviewed & clean

---

## Risk & Mitigation

| Risk | Mitigation |
|------|-----------|
| Database connection timeout | Implement connection pool dengan retry logic |
| JWT token leaked | Use secure secrets management (env vars, vaults) |
| Weak password security | Enforce strict validation + bcrypt dengan cost 12 |
| Rate limiting bypass | Use IP-based rate limiting + optional account-based |
| Test coverage low | Write tests untuk setiap use case & entity |

