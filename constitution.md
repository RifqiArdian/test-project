# Project Constitution

## Tech Stack
- Backend: Golang
- Database: PostgreSQL 15
- Authentication: JWT dengan refresh token

## Arsitektur
- Wajib menggunakan Clean Architecture (Domain → Application → Infrastructure)
- Semua API harus RESTful dan terdokumentasi dengan OpenAPI/Swagger
- Tidak boleh ada business logic di layer Controller

## Keamanan
- Semua input wajib divalidasi menggunakan class-validator
- Tidak boleh menyimpan credential di source code (wajib menggunakan environment variable)
- Semua endpoint sensitif wajib dilindungi rate limiting

## Standar Kode
- Test coverage minimum 80% untuk business logic
- Penamaan menggunakan Bahasa Inggris, komentar boleh Bahasa Indonesia
