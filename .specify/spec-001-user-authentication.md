# Spesifikasi: User Authentication

## ID Feature
Feature/001-user-authentication

## Deskripsi
Membangun fitur User Authentication lengkap dengan sistem JWT untuk manajemen sesi pengguna.

## Kemampuan yang Diinginkan
1. **Registrasi** - Mendaftar dengan email dan password
2. **Login** - Masuk dengan email dan password
3. **Refresh Token** - Refresh token otomatis tanpa logout
4. **Logout** - Keluar dari sistem

## Persyaratan Teknis (sesuai Constitution)

### Tech Stack
- Backend: Golang
- Database: PostgreSQL 15
- Authentication: JWT dengan refresh token

### Arsitektur
- Clean Architecture (Domain → Application → Infrastructure)
- API RESTful dengan dokumentasi OpenAPI/Swagger
- Tidak ada business logic di Controller

### Keamanan
- Validasi input menggunakan class-validator
- Tidak menyimpan credential di source code (environment variable)
- Rate limiting pada endpoint sensitif

### Testing
- Minimum 80% test coverage untuk business logic

## Endpoints yang Akan Dibuat

### 1. Register
- **Method**: POST
- **Path**: `/auth/register`
- **Request**: `{ email, password, fullName, phoneNumber }`
- **Response**: `{ id, email, fullName, phoneNumber, createdAt }`
- **Error Response**: `{ message: string, statusCode: number }`

### 2. Login
- **Method**: POST
- **Path**: `/auth/login`
- **Request**: `{ email, password }`
- **Response**: `{ accessToken, refreshToken, user }`

### 3. Refresh Token
- **Method**: POST
- **Path**: `/auth/refresh`
- **Request**: `{ refreshToken }`
- **Response**: `{ accessToken, refreshToken }`

### 4. Logout
- **Method**: POST
- **Path**: `/auth/logout`
- **Request**: `{ refreshToken }`
- **Response**: `{ success: true }`

## Domain Model

### User Entity
```
User:
  - id: UUID
  - email: string (unique)
  - password: string (hashed)
  - fullName: string
  - phoneNumber: string
  - createdAt: timestamp
  - updatedAt: timestamp
```

### Token Entity
```
RefreshToken:
  - id: UUID
  - userId: UUID
  - token: string (hashed)
  - expiresAt: timestamp
  - createdAt: timestamp
```

## Use Cases

### UC-001: Register User
- Input: email, password
- Proses: Validasi email, hash password, simpan ke DB
- Output: User baru dengan ID

### UC-002: Login User
- Input: email, password
- Proses: Cari user, verifikasi password, generate JWT tokens
- Output: access token dan refresh token

### UC-003: Refresh Access Token
- Input: refresh token
- Proses: Validasi refresh token, generate access token baru
- Output: access token baru

### UC-004: Logout User
- Input: refresh token
- Proses: Hapus/invalidate refresh token dari DB
- Output: Success status

## Password Validation Rules
- Minimum 8 karakter
- Harus mengandung uppercase (A-Z)
- Harus mengandung number (0-9)
- Harus mengandung special character (!@#$%^&*)

## Rate Limiting
- 10 requests per menit per IP untuk `/auth/register` dan `/auth/login`

## Token Configuration
- **Access Token**: Valid 15 menit
- **Refresh Token**: Valid 7 hari

## Email Verification
- Email verification **tidak diperlukan**, user langsung aktif setelah registrasi

## Error Response Format
```json
{
  "message": "string",
  "statusCode": number
}
```

## Acceptance Criteria

- [ ] User dapat registrasi dengan email unik, password terenkripsi, fullName, dan phoneNumber
- [ ] Password validation: min 8 char, uppercase, number, special character
- [ ] User dapat login dan menerima JWT tokens
- [ ] Access token valid selama 15 menit
- [ ] Refresh token valid selama 7 hari
- [ ] User dapat refresh access token sebelum expired
- [ ] User dapat logout dan refresh token terhapus
- [ ] Rate limiting 10 req/menit per IP untuk register dan login
- [ ] Email verification tidak diperlukan, user langsung aktif
- [ ] Semua error response menggunakan format `{ message, statusCode }`
- [ ] Test coverage minimum 80%
- [ ] API terdokumentasi dengan Swagger/OpenAPI

## Dependencies
- bcrypt (password hashing)
- jwt-go (JWT handling)
- postgres driver
- validation library

## Priority
High - Core feature untuk authentication sistem
