-- 0018_add_audit_log_metadata_columns.down.sql
ALTER TABLE admin_audit_logs DROP COLUMN IF EXISTS client_ip;
ALTER TABLE admin_audit_logs DROP COLUMN IF EXISTS user_agent;
ALTER TABLE admin_audit_logs DROP COLUMN IF EXISTS request_id;
