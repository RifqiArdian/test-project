# Task List: User Authentication Feature (Feature/001)

**Branch**: `feature/001-user-authentication`
**Total Tasks**: 28
**Estimated Duration**: 20.5 hours
**Target Coverage**: 80%+

---

## PHASE 1: Setup & Database (3 Tasks)

### Task 1: Setup Project Structure (Clean Architecture)
**Status**: NOT STARTED
**Estimated**: 1.5 hours
**Assigned To**: 

**Description**:
Create Clean Architecture folder structure for authentication module

**Acceptance Criteria**:
- [ ] Created `cmd/server/` directory with main.go placeholder
- [ ] Created `internal/auth/domain/` directory structure
- [ ] Created `internal/auth/application/` with usecases and dto subdirs
- [ ] Created `internal/auth/infrastructure/` with repository, crypto, api subdirs
- [ ] Created `pkg/errors/`, `pkg/response/`, `pkg/config/` directories
- [ ] Created `migrations/`, `tests/`, `docs/` directories
- [ ] Created `.gitkeep` files in empty directories
- [ ] Folder structure matches specification exactly
- [ ] No circular dependencies between layers

**Deliverables**:
- Project structure ready for implementation

**Notes**:
- Keep layers separated: no imports from infrastructure to domain
- Use interface-based design for dependencies

---

### Task 2: Konfigurasi PostgreSQL Connection
**Status**: NOT STARTED
**Estimated**: 1 hour
**Assigned To**: 

**Description**:
Setup PostgreSQL database connection with environment configuration

**Acceptance Criteria**:
- [ ] Created `.env` template with DB credentials
- [ ] Created `.env.example` for version control
- [ ] Implemented database connection factory in `pkg/config/database.go`
- [ ] Connection pool configured (min 5, max 25 connections)
- [ ] Implemented graceful connection close
- [ ] Added connection timeout (30 seconds)
- [ ] Added retry logic for connection failures
- [ ] Error handling for connection errors
- [ ] Connection can be tested successfully
- [ ] Database configuration can be read from environment variables

**Deliverables**:
- `pkg/config/database.go` with connection factory
- `.env.example` template
- README section on database setup

**Environment Variables**:
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=auth_db
DB_SSL_MODE=disable
```

**Notes**:
- Use github.com/lib/pq driver
- Test with actual PostgreSQL 15 instance
- Include connection string logging for debugging

---

### Task 3: Database Migrations - Users & Refresh Tokens Tables
**Status**: NOT STARTED
**Estimated**: 1 hour
**Assigned To**: 

**Description**:
Create database schema migrations for users and refresh_tokens tables

**Acceptance Criteria**:
- [ ] Created `migrations/001_create_users_table.up.sql`
- [ ] Created `migrations/001_create_users_table.down.sql` (rollback)
- [ ] Created `migrations/002_create_refresh_tokens_table.up.sql`
- [ ] Created `migrations/002_create_refresh_tokens_table.down.sql`
- [ ] Users table has all required fields: id, email, password_hash, full_name, phone_number, created_at, updated_at
- [ ] Email column is UNIQUE and indexed
- [ ] RefreshTokens table has: id, user_id, token_hash, expires_at, created_at
- [ ] Foreign key constraint from refresh_tokens.user_id to users.id with CASCADE
- [ ] Indexes created on: users(email), refresh_tokens(user_id)
- [ ] Migrations can run successfully on PostgreSQL 15
- [ ] Migrations can rollback successfully
- [ ] All timestamps use UTC timezone

**Deliverables**:
- Migration files in `migrations/` directory
- Migration runner script (golang-migrate compatible)

**Migration SQL**:
```sql
-- 001_create_users_table.up.sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255),
    phone_number VARCHAR(20),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_users_email ON users(email);

-- 002_create_refresh_tokens_table.up.sql
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
```

**Notes**:
- Use golang-migrate for migration management
- Test rollback functionality
- Ensure migrations are idempotent

---

## PHASE 2: Domain Layer (4 Tasks)

### Task 4: User Entity & Value Objects
**Status**: NOT STARTED
**Estimated**: 45 minutes
**Assigned To**: 

**Description**:
Create User entity with value objects and validation logic

**File**: `internal/auth/domain/entities.go`

**Acceptance Criteria**:
- [ ] Created User struct with fields: ID, Email, PasswordHash, FullName, PhoneNumber, CreatedAt, UpdatedAt
- [ ] Created Email value object with validation
- [ ] Created Password value object with validation
- [ ] Email validation: valid format, lowercase
- [ ] Password validation: min 8 chars, uppercase, number, special char
- [ ] All value objects immutable (no setters)
- [ ] Created User constructor with validation
- [ ] User ID is UUID type
- [ ] Error types for validation failures defined
- [ ] Test coverage for all validators

**Deliverables**:
- `internal/auth/domain/entities.go` with User, Email, Password value objects
- Custom error types for domain validation

**Example Structure**:
```go
type User struct {
    ID           uuid.UUID
    Email        Email
    PasswordHash string
    FullName     string
    PhoneNumber  string
    CreatedAt    time.Time
    UpdatedAt    time.Time
}

type Email string

func NewEmail(value string) (Email, error) {
    // validation logic
}

type Password string

func NewPassword(value string) (Password, error) {
    // validation logic
}
```

**Notes**:
- Use strict validation for Email and Password
- Validation errors should be descriptive
- Make value objects comparable for testing

---

### Task 5: RefreshToken Entity
**Status**: NOT STARTED
**Estimated**: 30 minutes
**Assigned To**: 

**Description**:
Create RefreshToken entity for token management

**File**: `internal/auth/domain/entities.go` (add to existing)

**Acceptance Criteria**:
- [ ] Created RefreshToken struct: ID, UserID, TokenHash, ExpiresAt, CreatedAt
- [ ] Created constructor with validation
- [ ] Added IsExpired() method to check token validity
- [ ] Added IsValid() method for combined checks
- [ ] Token hash is non-nil and non-empty
- [ ] ExpiresAt is in future
- [ ] Handles timezone correctly (UTC)
- [ ] Error handling for invalid tokens

**Deliverables**:
- RefreshToken entity added to `internal/auth/domain/entities.go`

**Example Methods**:
```go
func (rt *RefreshToken) IsExpired() bool {
    return time.Now().UTC().After(rt.ExpiresAt)
}

func (rt *RefreshToken) IsValid() bool {
    return rt.TokenHash != "" && !rt.IsExpired()
}
```

---

### Task 6: Password Hasher Interface
**Status**: NOT STARTED
**Estimated**: 20 minutes
**Assigned To**: 

**Description**:
Define PasswordHasher interface for dependency injection

**File**: `internal/auth/domain/services.go`

**Acceptance Criteria**:
- [ ] Created PasswordHasher interface with methods: Hash(password string) (hash string, error), Verify(hash, password string) (bool, error)
- [ ] Interface defined in domain layer (no implementation)
- [ ] Clear documentation for methods
- [ ] Error types defined for hash operations
- [ ] No external dependencies in interface definition

**Deliverables**:
- PasswordHasher interface in `internal/auth/domain/services.go`

---

### Task 7: JWT Token Manager Interface
**Status**: NOT STARTED
**Estimated**: 30 minutes
**Assigned To**: 

**Description**:
Define JWT token manager interfaces for access and refresh tokens

**File**: `internal/auth/domain/services.go` (add to existing)

**Acceptance Criteria**:
- [ ] Created TokenManager interface with methods: GenerateAccessToken(userID uuid.UUID) (token string, error), GenerateRefreshToken(userID uuid.UUID, duration time.Duration) (token string, error), ValidateAccessToken(token string) (userID uuid.UUID, error), ValidateRefreshToken(token string) (userID uuid.UUID, error), GetTokenClaims(token string) (claims map[string]interface{}, error)
- [ ] Token claims include: user_id, exp (expiration), iat (issued at), token_type
- [ ] Error types for token validation failures
- [ ] No external dependencies in interface definition

**Deliverables**:
- TokenManager interface in `internal/auth/domain/services.go`

**Expected Claims**:
```go
{
    "user_id": "uuid-string",
    "exp": 1234567890,
    "iat": 1234567800,
    "token_type": "access" // or "refresh"
}
```

---

## PHASE 3: Application Layer (4 Tasks)

### Task 8: RegisterUserUseCase
**Status**: NOT STARTED
**Estimated**: 1 hour
**Assigned To**: 

**Description**:
Implement user registration use case

**File**: `internal/auth/application/usecases/register.go`

**Acceptance Criteria**:
- [ ] Created RegisterUserUseCase struct with dependencies: userRepo, passwordHasher, eventPublisher
- [ ] Created Execute(email, password, fullName, phoneNumber string) (userID uuid.UUID, error) method
- [ ] Email validation (valid format, lowercase)
- [ ] Password validation (8+ chars, uppercase, number, special char)
- [ ] Checks for duplicate email before creating user
- [ ] Hashes password using PasswordHasher
- [ ] Saves user to repository
- [ ] Returns user ID on success
- [ ] Proper error handling with custom error types
- [ ] All business logic is here (not in handlers)
- [ ] No external HTTP concerns

**Deliverables**:
- `internal/auth/application/usecases/register.go`
- Error types for registration failures

**Errors to Handle**:
- InvalidEmailError
- InvalidPasswordError
- DuplicateEmailError
- DatabaseError

---

### Task 9: LoginUserUseCase
**Status**: NOT STARTED
**Estimated**: 1 hour
**Assigned To**: 

**Description**:
Implement user login use case with JWT token generation

**File**: `internal/auth/application/usecases/login.go`

**Acceptance Criteria**:
- [ ] Created LoginUserUseCase struct with dependencies: userRepo, passwordHasher, tokenManager, refreshTokenRepo
- [ ] Created Execute(email, password string) (accessToken, refreshToken string, error) method
- [ ] Finds user by email
- [ ] Verifies password against hash
- [ ] Generates access token (15 minutes)
- [ ] Generates refresh token (7 days)
- [ ] Stores refresh token hash in database
- [ ] Returns both tokens on success
- [ ] Proper error handling (user not found, invalid password)
- [ ] No sensitive data in error messages
- [ ] All business logic in use case

**Deliverables**:
- `internal/auth/application/usecases/login.go`

**Errors to Handle**:
- InvalidCredentialsError (generic)
- UserNotFoundError
- DatabaseError

**Token Response Structure**:
```go
type LoginResponse struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    User         UserDTO `json:"user"`
}
```

---

### Task 10: RefreshTokenUseCase
**Status**: NOT STARTED
**Estimated**: 45 minutes
**Assigned To**: 

**Description**:
Implement token refresh use case

**File**: `internal/auth/application/usecases/refresh.go`

**Acceptance Criteria**:
- [ ] Created RefreshTokenUseCase struct with dependencies: refreshTokenRepo, tokenManager
- [ ] Created Execute(refreshToken string) (newAccessToken, newRefreshToken string, error) method
- [ ] Validates refresh token (format, signature, expiry)
- [ ] Retrieves user ID from token
- [ ] Generates new access token (15 minutes)
- [ ] Generates new refresh token (7 days)
- [ ] Updates refresh token in database (optional: keeps old one valid for 30 sec grace period)
- [ ] Returns new tokens on success
- [ ] Proper error handling for expired/invalid tokens
- [ ] Logs suspicious token usage

**Deliverables**:
- `internal/auth/application/usecases/refresh.go`

**Errors to Handle**:
- InvalidTokenError
- ExpiredTokenError
- DatabaseError

---

### Task 11: LogoutUserUseCase
**Status**: NOT STARTED
**Estimated**: 30 minutes
**Assigned To**: 

**Description**:
Implement user logout use case with token revocation

**File**: `internal/auth/application/usecases/logout.go`

**Acceptance Criteria**:
- [ ] Created LogoutUserUseCase struct with dependency: refreshTokenRepo
- [ ] Created Execute(refreshToken string) error method
- [ ] Validates token format
- [ ] Extracts user ID from token
- [ ] Deletes refresh token from database
- [ ] Returns success even if token already deleted (idempotent)
- [ ] Proper error handling
- [ ] Logs logout events

**Deliverables**:
- `internal/auth/application/usecases/logout.go`

**Optional Enhancement**:
- Delete all refresh tokens for user (secure logout)
- Add optional parameter to LogoutAll

---

## PHASE 4: Infrastructure Layer (4 Tasks)

### Task 12: BcryptPasswordHasher Implementation
**Status**: NOT STARTED
**Estimated**: 30 minutes
**Assigned To**: 

**Description**:
Implement PasswordHasher interface using bcrypt

**File**: `internal/auth/infrastructure/crypto/bcrypt_hasher.go`

**Acceptance Criteria**:
- [ ] Created BcryptPasswordHasher struct
- [ ] Implemented Hash(password string) (hash string, error) using bcrypt.GenerateFromPassword with cost 12
- [ ] Implemented Verify(hash, password string) (bool, error) using bcrypt.CompareHashAndPassword
- [ ] Hash method returns error for empty passwords
- [ ] Verify method handles invalid hash format gracefully
- [ ] No maximum password length issues
- [ ] Performance acceptable (cost 12 takes ~250ms)
- [ ] Consistent hashing across calls
- [ ] Tests for hash and verify

**Deliverables**:
- `internal/auth/infrastructure/crypto/bcrypt_hasher.go`
- Unit tests

**Implementation Notes**:
```go
// Cost 12 is recommended for 2024
// Takes ~250ms per hash
// Use golang.org/x/crypto/bcrypt
```

---

### Task 13: JWTTokenManager Implementation
**Status**: NOT STARTED
**Estimated**: 1.5 hours
**Assigned To**: 

**Description**:
Implement TokenManager interface using JWT

**File**: `internal/auth/infrastructure/crypto/jwt_manager.go`

**Acceptance Criteria**:
- [ ] Created JWTTokenManager struct with secret key
- [ ] Implemented GenerateAccessToken(userID uuid.UUID) (token string, error)
- [ ] Implemented GenerateRefreshToken(userID uuid.UUID, duration time.Duration) (token string, error)
- [ ] Implemented ValidateAccessToken(token string) (userID uuid.UUID, error)
- [ ] Implemented ValidateRefreshToken(token string) (userID uuid.UUID, error)
- [ ] Implemented GetTokenClaims(token string) (claims map[string]interface{}, error)
- [ ] Uses HS256 algorithm (HMAC with SHA-256)
- [ ] Access token expires in 15 minutes
- [ ] Refresh token expires in 7 days (configurable)
- [ ] Claims include: user_id, exp, iat, token_type, jti (unique ID)
- [ ] Validates token signature and expiry
- [ ] Handles invalid/expired tokens gracefully
- [ ] Secret key at least 32 characters
- [ ] All timestamps in UTC
- [ ] No token leakage in error messages

**Deliverables**:
- `internal/auth/infrastructure/crypto/jwt_manager.go`
- Unit tests for all token operations

**Secret Key Management**:
```go
// Read from environment
// Minimum 32 characters
// Example: "your-super-secret-key-at-least-32-characters-long"
```

**Token Structure**:
```
Header: {
  "alg": "HS256",
  "typ": "JWT"
}

Payload: {
  "user_id": "uuid",
  "exp": 1234567890,
  "iat": 1234567800,
  "token_type": "access|refresh",
  "jti": "unique-jwt-id"
}

Signature: HMAC-SHA256(base64(header).base64(payload), secret)
```

**Notes**:
- Use github.com/golang-jwt/jwt/v5
- Implement custom claims struct

---

### Task 14: PostgreSQL UserRepository
**Status**: NOT STARTED
**Estimated**: 1 hour
**Assigned To**: 

**Description**:
Implement user repository for database operations

**File**: `internal/auth/infrastructure/repository/user_repository.go`

**Acceptance Criteria**:
- [ ] Created UserRepository struct with DB connection
- [ ] Implemented Create(user *domain.User) error method
- [ ] Implemented FindByEmail(email string) (*domain.User, error) method
- [ ] Implemented FindByID(id uuid.UUID) (*domain.User, error) method
- [ ] CREATE query: insert user data, return no rows (use RETURNING for ID if needed)
- [ ] FIND BY EMAIL query: check for existence, return user data or nil
- [ ] FIND BY ID query: check for existence, return user data or nil
- [ ] Proper error handling: duplicate email, user not found, DB errors
- [ ] Maps database rows to domain.User objects
- [ ] SQL queries are safe from injection (use parameterized queries)
- [ ] Transactions handled properly
- [ ] Timeout handling for DB queries (10-30 seconds)

**Deliverables**:
- `internal/auth/infrastructure/repository/user_repository.go`
- Integration tests with test database

**Errors to Return**:
- DuplicateEmailError (when email exists)
- UserNotFoundError (when no user found)
- DatabaseError (for other DB issues)

---

### Task 15: PostgreSQL RefreshTokenRepository
**Status**: NOT STARTED
**Estimated**: 1 hour
**Assigned To**: 

**Description**:
Implement refresh token repository for database operations

**File**: `internal/auth/infrastructure/repository/refresh_token_repository.go`

**Acceptance Criteria**:
- [ ] Created RefreshTokenRepository struct with DB connection
- [ ] Implemented Create(token *domain.RefreshToken) error method
- [ ] Implemented FindByToken(tokenHash string) (*domain.RefreshToken, error) method
- [ ] Implemented DeleteByToken(tokenHash string) error method
- [ ] Implemented DeleteByUserID(userID uuid.UUID) error method (logout all)
- [ ] CREATE query: insert token with expires_at
- [ ] FIND query: return token or nil if not found
- [ ] DELETE queries: handle cascade properly
- [ ] Proper error handling: duplicate token, not found, DB errors
- [ ] SQL queries parameterized (no injection risks)
- [ ] Timeout handling for DB queries

**Deliverables**:
- `internal/auth/infrastructure/repository/refresh_token_repository.go`
- Integration tests with test database

**Notes**:
- Store token_hash, not plain token (hash with SHA256)
- DeleteByUserID useful for security logout
- Consider adding index on expires_at for cleanup queries

---

## PHASE 5: API Handlers (4 Tasks)

### Task 16: Register Endpoint Handler
**Status**: NOT STARTED
**Estimated**: 45 minutes
**Assigned To**: 

**Description**:
Implement HTTP POST /auth/register endpoint

**File**: `internal/auth/infrastructure/api/handlers/register_handler.go`

**Acceptance Criteria**:
- [ ] Created RegisterHandler with dependency on RegisterUserUseCase
- [ ] HTTP method: POST
- [ ] Path: /auth/register
- [ ] Accepts JSON request body: { email, password, fullName, phoneNumber }
- [ ] Validates all fields present and non-empty
- [ ] Calls RegisterUserUseCase.Execute()
- [ ] Returns 201 Created on success with user ID
- [ ] Returns 400 Bad Request for validation errors
- [ ] Returns 409 Conflict for duplicate email
- [ ] Returns 500 Internal Server Error for system errors
- [ ] Response format: { "id": "uuid", "email": "...", "fullName": "...", "phoneNumber": "...", "createdAt": "ISO8601" }
- [ ] Error format: { "message": "...", "statusCode": number }
- [ ] No sensitive data in error messages
- [ ] Logs registration attempts

**Deliverables**:
- `internal/auth/infrastructure/api/handlers/register_handler.go`
- Request and response DTOs

**Request Example**:
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "fullName": "John Doe",
  "phoneNumber": "+1234567890"
}
```

**Success Response (201)**:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "fullName": "John Doe",
  "phoneNumber": "+1234567890",
  "createdAt": "2026-05-13T10:30:00Z"
}
```

**Error Response (400)**:
```json
{
  "message": "Password must be at least 8 characters",
  "statusCode": 400
}
```

---

### Task 17: Login Endpoint Handler
**Status**: NOT STARTED
**Estimated**: 45 minutes
**Assigned To**: 

**Description**:
Implement HTTP POST /auth/login endpoint

**File**: `internal/auth/infrastructure/api/handlers/login_handler.go`

**Acceptance Criteria**:
- [ ] HTTP method: POST
- [ ] Path: /auth/login
- [ ] Accepts JSON request body: { email, password }
- [ ] Validates both fields present and non-empty
- [ ] Calls LoginUserUseCase.Execute()
- [ ] Returns 200 OK on success with tokens and user data
- [ ] Returns 400 Bad Request for validation errors
- [ ] Returns 401 Unauthorized for invalid credentials (generic message)
- [ ] Returns 500 Internal Server Error for system errors
- [ ] Response format: { "accessToken": "...", "refreshToken": "...", "user": {...} }
- [ ] Sets secure HTTP-only cookies for tokens (optional)
- [ ] Returns tokens in both body and headers
- [ ] No account existence disclosure in error messages
- [ ] Logs login attempts with timestamp

**Deliverables**:
- `internal/auth/infrastructure/api/handlers/login_handler.go`
- Request and response DTOs

**Request Example**:
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**Success Response (200)**:
```json
{
  "accessToken": "eyJhbGc...",
  "refreshToken": "eyJhbGc...",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "fullName": "John Doe"
  }
}
```

**Error Response (401)**:
```json
{
  "message": "Invalid email or password",
  "statusCode": 401
}
```

---

### Task 18: Refresh Token Endpoint Handler
**Status**: NOT STARTED
**Estimated**: 30 minutes
**Assigned To**: 

**Description**:
Implement HTTP POST /auth/refresh endpoint

**File**: `internal/auth/infrastructure/api/handlers/refresh_handler.go`

**Acceptance Criteria**:
- [ ] HTTP method: POST
- [ ] Path: /auth/refresh
- [ ] Accepts JSON request body: { refreshToken } or reads from Authorization header
- [ ] Validates refresh token present and non-empty
- [ ] Calls RefreshTokenUseCase.Execute()
- [ ] Returns 200 OK with new tokens
- [ ] Returns 400 Bad Request for missing token
- [ ] Returns 401 Unauthorized for invalid/expired token
- [ ] Returns 500 Internal Server Error for system errors
- [ ] Response format: { "accessToken": "...", "refreshToken": "..." }
- [ ] Token rotation: new refresh token issued
- [ ] Old refresh token invalidated after grace period (optional: 30 seconds)
- [ ] No token value in error messages
- [ ] Logs token refresh attempts

**Deliverables**:
- `internal/auth/infrastructure/api/handlers/refresh_handler.go`

**Request Example**:
```json
{
  "refreshToken": "eyJhbGc..."
}
```

**Success Response (200)**:
```json
{
  "accessToken": "eyJhbGc...",
  "refreshToken": "eyJhbGc..."
}
```

---

### Task 19: Logout Endpoint Handler
**Status**: NOT STARTED
**Estimated**: 30 minutes
**Assigned To**: 

**Description**:
Implement HTTP POST /auth/logout endpoint

**File**: `internal/auth/infrastructure/api/handlers/logout_handler.go`

**Acceptance Criteria**:
- [ ] HTTP method: POST
- [ ] Path: /auth/logout
- [ ] Accepts JSON request body: { refreshToken } or reads from Authorization header
- [ ] Validates refresh token present and non-empty
- [ ] Calls LogoutUserUseCase.Execute()
- [ ] Returns 200 OK on success
- [ ] Returns 400 Bad Request for missing token
- [ ] Returns 500 Internal Server Error for system errors
- [ ] Response format: { "success": true, "message": "Logged out successfully" }
- [ ] Idempotent: returns 200 even if token already deleted
- [ ] Clears HTTP-only cookies (if used)
- [ ] Logs logout events with user ID
- [ ] No token value in error messages

**Deliverables**:
- `internal/auth/infrastructure/api/handlers/logout_handler.go`

**Request Example**:
```json
{
  "refreshToken": "eyJhbGc..."
}
```

**Success Response (200)**:
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

---

## PHASE 6: Middleware & Validation (3 Tasks)

### Task 20: Request Validation Middleware
**Status**: NOT STARTED
**Estimated**: 45 minutes
**Assigned To**: 

**Description**:
Implement request body validation middleware

**File**: `internal/auth/infrastructure/api/middlewares/validation.go`

**Acceptance Criteria**:
- [ ] Created ValidateRequest middleware
- [ ] Validates request JSON structure
- [ ] Validates email format (RFC 5322 compliant or similar)
- [ ] Validates password: min 8 chars, uppercase, number, special char
- [ ] Validates fullName: non-empty, max 255 chars
- [ ] Validates phoneNumber: valid format (basic check)
- [ ] Returns 422 Unprocessable Entity for validation errors
- [ ] Error response includes field-level error details
- [ ] Uses go-playground/validator package
- [ ] Middleware chains with HTTP handlers
- [ ] Custom error messages for each validation rule
- [ ] Performance acceptable (< 5ms per request)

**Deliverables**:
- `internal/auth/infrastructure/api/middlewares/validation.go`
- Validation error response formatter

**Error Response (422)**:
```json
{
  "message": "Validation error",
  "statusCode": 422,
  "errors": {
    "email": "Invalid email format",
    "password": "Password must contain at least one uppercase letter"
  }
}
```

---

### Task 21: Rate Limiting Middleware
**Status**: NOT STARTED
**Estimated**: 1.5 hours
**Assigned To**: 

**Description**:
Implement rate limiting middleware (10 requests per minute per IP)

**File**: `internal/auth/infrastructure/api/middlewares/rate_limit.go`

**Acceptance Criteria**:
- [ ] Created RateLimitMiddleware
- [ ] Rate limit: 10 requests per minute per client IP
- [ ] Extracts client IP from X-Forwarded-For header or remote address
- [ ] Uses in-memory store with cleanup (suitable for single server)
- [ ] Returns 429 Too Many Requests when limit exceeded
- [ ] Includes Retry-After header with seconds to wait
- [ ] Rate limit info in response headers: X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset
- [ ] Resets counter every 60 seconds
- [ ] Cleans up old entries to prevent memory leak
- [ ] Applies to /auth/register and /auth/login endpoints
- [ ] Logs rate limit violations
- [ ] Handles clock skew gracefully

**Deliverables**:
- `internal/auth/infrastructure/api/middlewares/rate_limit.go`
- Optional: Redis-based rate limiting for distributed systems

**Error Response (429)**:
```json
{
  "message": "Too many requests. Please try again later.",
  "statusCode": 429
}
```

**Response Headers**:
```
X-RateLimit-Limit: 10
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1683974400
Retry-After: 45
```

**Optional: Redis Implementation**:
- For distributed systems, use Redis for shared rate limit state
- Package: github.com/go-redis/redis
- Key format: `rate_limit:{ip_address}:{minute}`

---

### Task 22: JWT Authentication Middleware
**Status**: NOT STARTED
**Estimated**: 45 minutes
**Assigned To**: 

**Description**:
Implement JWT authentication middleware for protected endpoints

**File**: `internal/auth/infrastructure/api/middlewares/jwt_auth.go`

**Acceptance Criteria**:
- [ ] Created JWTAuthMiddleware
- [ ] Extracts token from Authorization header (Bearer scheme)
- [ ] Validates JWT signature and expiry
- [ ] Extracts user ID from token claims
- [ ] Adds user ID to request context for handlers
- [ ] Returns 401 Unauthorized for missing/invalid token
- [ ] Returns 401 Unauthorized for expired token
- [ ] Includes clear error messages (token missing, invalid, expired)
- [ ] Skips authentication for public endpoints (/auth/register, /auth/login)
- [ ] Logs authentication failures
- [ ] Validates token format before signature check
- [ ] No token value in error messages

**Deliverables**:
- `internal/auth/infrastructure/api/middlewares/jwt_auth.go`
- Context utility functions for extracting user ID

**Error Response (401)**:
```json
{
  "message": "Unauthorized: Invalid or expired token",
  "statusCode": 401
}
```

**Authorization Header Format**:
```
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Context Usage in Handlers**:
```go
userID := ctx.Value("user_id").(uuid.UUID)
```

---

## PHASE 7: Testing (4 Tasks)

### Task 23: Domain Layer Unit Tests
**Status**: NOT STARTED
**Estimated**: 1.5 hours
**Assigned To**: 

**Description**:
Write unit tests for domain entities and value objects

**File**: `tests/unit/domain_test.go`

**Acceptance Criteria**:
- [ ] Tests for Email value object validation
- [ ] Tests for Password value object validation (all rules)
- [ ] Tests for User entity creation
- [ ] Tests for RefreshToken entity methods (IsExpired, IsValid)
- [ ] Tests for all validation error cases
- [ ] Tests for edge cases (empty strings, max lengths, special chars)
- [ ] Minimum 90% coverage for domain layer
- [ ] All tests pass with `go test ./...`
- [ ] Tests use table-driven approach
- [ ] Clear test names describing what is tested
- [ ] No external dependencies (domain is pure)

**Deliverables**:
- `tests/unit/domain_test.go` with comprehensive test suite

**Test Examples**:
```go
// Password validation tests
func TestPasswordValidation(t *testing.T) {
    tests := []struct {
        password string
        valid    bool
        err      string
    }{
        {"shortpwd", false, "too short"},
        {"NoNumbers!", false, "no numbers"},
        {"Nospecial123", false, "no special char"},
        {"ValidPass123!", true, ""},
    }
}
```

---

### Task 24: Use Case Unit Tests
**Status**: NOT STARTED
**Estimated**: 2 hours
**Assigned To**: 

**Description**:
Write unit tests for use cases with mocked dependencies

**File**: `tests/unit/usecases_test.go`

**Acceptance Criteria**:
- [ ] Tests for RegisterUserUseCase (success, validation errors, duplicate email)
- [ ] Tests for LoginUserUseCase (success, user not found, invalid password)
- [ ] Tests for RefreshTokenUseCase (success, invalid token, expired token)
- [ ] Tests for LogoutUserUseCase (success, idempotent)
- [ ] All use case methods tested
- [ ] Mock implementations of repositories and services
- [ ] Error handling tested
- [ ] Business logic path tested
- [ ] Minimum 85% coverage for application layer
- [ ] Tests use dependency injection
- [ ] All tests pass

**Deliverables**:
- `tests/unit/usecases_test.go`
- Mock implementations for repositories and services

**Mock Pattern**:
```go
type mockUserRepository struct {
    createFunc func(*domain.User) error
    findByEmailFunc func(string) (*domain.User, error)
}

func (m *mockUserRepository) Create(user *domain.User) error {
    return m.createFunc(user)
}
```

---

### Task 25: Integration Tests
**Status**: NOT STARTED
**Estimated**: 1.5 hours
**Assigned To**: 

**Description**:
Write integration tests with real database

**File**: `tests/integration/repository_test.go` and `tests/integration/usecase_test.go`

**Acceptance Criteria**:
- [ ] Uses test PostgreSQL database
- [ ] Tests UserRepository CRUD operations
- [ ] Tests RefreshTokenRepository CRUD operations
- [ ] Tests password hashing and verification
- [ ] Tests JWT token generation and validation
- [ ] Tests use cases with real repositories
- [ ] Database state clean between tests
- [ ] All database operations verified in test DB
- [ ] Error conditions tested (duplicates, not found, etc)
- [ ] Minimum 75% coverage for infrastructure layer
- [ ] Tests use transactions for isolation
- [ ] All tests pass

**Deliverables**:
- `tests/integration/repository_test.go`
- `tests/integration/usecase_test.go`
- Test database setup/teardown functions
- `docker-compose.test.yml` for test database

**Setup Pattern**:
```go
func setupTestDB(t *testing.T) *sql.DB {
    db, err := sql.Open("postgres", "postgres://test:test@localhost/auth_test")
    // cleanup at end
    t.Cleanup(func() { db.Close() })
}
```

---

### Task 26: API Endpoint Tests (E2E)
**Status**: NOT STARTED
**Estimated**: 2 hours
**Assigned To**: 

**Description**:
Write end-to-end tests for API endpoints

**File**: `tests/e2e/api_test.go`

**Acceptance Criteria**:
- [ ] Tests POST /auth/register endpoint (success, validation errors, duplicate)
- [ ] Tests POST /auth/login endpoint (success, invalid credentials, user not found)
- [ ] Tests POST /auth/refresh endpoint (success, invalid token, expired token)
- [ ] Tests POST /auth/logout endpoint (success, idempotent)
- [ ] Tests rate limiting (< 10 requests/min succeeds, > 10 fails with 429)
- [ ] Tests all HTTP status codes (201, 200, 400, 401, 422, 429, 500)
- [ ] Tests response format compliance
- [ ] Tests error message format
- [ ] All response headers validated
- [ ] Response times acceptable
- [ ] Minimum 80% coverage for handlers
- [ ] All tests pass
- [ ] Uses test server (httptest.Server)

**Deliverables**:
- `tests/e2e/api_test.go` with comprehensive API tests
- HTTP test helper functions

**Test Pattern**:
```go
func TestRegisterEndpoint(t *testing.T) {
    server := setupTestServer(t)
    defer server.Close()
    
    body := `{"email":"test@example.com","password":"SecurePass123!"}`
    resp, err := http.Post(server.URL+"/auth/register", "application/json", strings.NewReader(body))
    
    if resp.StatusCode != 201 {
        t.Errorf("expected 201, got %d", resp.StatusCode)
    }
}
```

---

## PHASE 8: Documentation (2 Tasks)

### Task 27: OpenAPI/Swagger Documentation
**Status**: NOT STARTED
**Estimated**: 1 hour
**Assigned To**: 

**Description**:
Generate and maintain OpenAPI/Swagger documentation

**File**: `docs/swagger.yaml` and `docs/swagger.json`

**Acceptance Criteria**:
- [ ] Complete OpenAPI 3.0 specification
- [ ] All 4 endpoints documented (register, login, refresh, logout)
- [ ] Request/response schemas documented
- [ ] All status codes documented (200, 201, 400, 401, 422, 429, 500)
- [ ] Error response schemas consistent
- [ ] Authentication scheme documented (Bearer JWT)
- [ ] Rate limiting documented in operation description
- [ ] Example requests and responses
- [ ] All required fields marked
- [ ] Field validation rules documented
- [ ] Swagger UI accessible at /docs/swagger/
- [ ] Can be imported into Postman

**Deliverables**:
- `docs/swagger.yaml` or `docs/swagger.json`
- Swagger UI HTML generation

**Example Endpoint**:
```yaml
/auth/register:
  post:
    summary: Register new user
    requestBody:
      required: true
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/RegisterRequest'
    responses:
      '201':
        description: User created successfully
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/User'
```

**Tools**:
- Option 1: Use swag CLI (github.com/swaggo/swag)
- Option 2: Manual YAML file
- Option 3: Generate from code annotations

---

### Task 28: API Usage Documentation & README
**Status**: NOT STARTED
**Estimated**: 1 hour
**Assigned To**: 

**Description**:
Create comprehensive README and usage documentation

**File**: `docs/README.md`, `docs/SETUP.md`, `docs/API.md`

**Acceptance Criteria**:
- [ ] README with feature overview and quick start
- [ ] SETUP.md with environment configuration
- [ ] API.md with endpoint examples and responses
- [ ] Example requests (curl, JavaScript, Go)
- [ ] Environment variables documented
- [ ] Database setup instructions
- [ ] Running tests instructions
- [ ] Deployment guidelines
- [ ] Troubleshooting section
- [ ] Contributing guidelines
- [ ] Security best practices documented
- [ ] All external links working

**Deliverables**:
- `README.md` in project root
- `docs/SETUP.md` - Setup & Configuration
- `docs/API.md` - API usage guide
- `docs/SECURITY.md` - Security guidelines
- `docs/TESTING.md` - Testing instructions

**README Sections**:
1. Overview & Features
2. Technology Stack
3. Quick Start
4. Environment Setup
5. API Endpoints (link to API.md)
6. Testing
7. Troubleshooting
8. Contributing

**Example Requests**:
```bash
# Register
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email":"user@example.com",
    "password":"SecurePass123!",
    "fullName":"John Doe",
    "phoneNumber":"+1234567890"
  }'

# Login
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email":"user@example.com",
    "password":"SecurePass123!"
  }'
```

---

## Summary

**Total Tasks**: 28
**Estimated Duration**: 20.5 hours
**Target Test Coverage**: 80%+
**Quality Gates**:
- All tests passing
- Code coverage ≥ 80%
- No SQL injection vulnerabilities
- No JWT bypass vulnerabilities
- All acceptance criteria met
- Code reviewed and approved
- Documentation complete

**Definition of Done (per task)**:
- Code written and tested locally
- All acceptance criteria met
- Peer review completed
- Merged to feature branch
- CI/CD pipeline passing
- Updated documentation

---

*Generated: May 13, 2026*
*Feature: User Authentication*
*Branch: feature/001-user-authentication*
