-- 0020_add_user_lock_flag.up.sql
ALTER TABLE users ADD COLUMN is_locked BOOLEAN NOT NULL DEFAULT FALSE;
