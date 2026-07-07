package repo

import (
	"context"

	"ecommerce/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AdminRepo manages database queries for administrator tasks like audit logging.
type AdminRepo struct {
	pool *pgxpool.Pool
}

// NewAdminRepo constructs and returns a new AdminRepo with connection pool injected.
func NewAdminRepo(pool *pgxpool.Pool) *AdminRepo {
	return &AdminRepo{pool: pool}
}

// WriteAuditLog inserts a new log record into the admin_audit_logs table.
func (r *AdminRepo) WriteAuditLog(ctx context.Context, log domain.AdminAuditLog) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO admin_audit_logs (id, admin_user_id, action, target_type, target_id, before, after, client_ip, user_agent, request_id, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, now())
	`, log.AdminUserID, log.Action, log.TargetType, log.TargetID, log.Before, log.After, log.ClientIP, log.UserAgent, log.RequestID)
	return err
}
