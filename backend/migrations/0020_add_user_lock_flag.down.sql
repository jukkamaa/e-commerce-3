-- 0020_add_user_lock_flag.down.sql
ALTER TABLE users DROP COLUMN is_locked;
