-- 0018_add_audit_log_metadata_columns.up.sql
ALTER TABLE admin_audit_logs ADD COLUMN IF NOT EXISTS client_ip text;
ALTER TABLE admin_audit_logs ADD COLUMN IF NOT EXISTS user_agent text;
ALTER TABLE admin_audit_logs ADD COLUMN IF NOT EXISTS request_id text;
