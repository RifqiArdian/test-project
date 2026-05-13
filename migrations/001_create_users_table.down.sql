-- 001_create_users_table.down.sql
-- Rollback: Drop users table

DROP INDEX IF EXISTS idx_users_created_at;
DROP INDEX IF EXISTS idx_users_email;
DROP TABLE IF EXISTS users;
