package domain

import "time"

// AdminAuditLog represents a log entry of administrative actions/state changes.
type AdminAuditLog struct {
	ID          string    `json:"id"`
	AdminUserID string    `json:"admin_user_id"`
	Action      string    `json:"action"`
	TargetType  string    `json:"target_type"`
	TargetID    *string   `json:"target_id,omitempty"`
	Before      []byte    `json:"before,omitempty"`
	After       []byte    `json:"after,omitempty"`
	ClientIP    *string   `json:"client_ip,omitempty"`
	UserAgent   *string   `json:"user_agent,omitempty"`
	RequestID   *string   `json:"request_id,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
