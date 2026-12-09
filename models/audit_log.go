package models

import (
	"encoding/json"
	"time"
)

type AuditLog struct {
	ID          int64           `json:"id"`
	UserID      *int64          `json:"user_id"`
	ActorName   *string         `json:"actor_name"`
	Event       string          `json:"event"`
	Module      string          `json:"module"`
	EntityType  *string         `json:"entity_type"`
	EntityID    *string         `json:"entity_id"`
	Description *string         `json:"description"`
	OldValues   json.RawMessage `json:"old_values"`
	NewValues   json.RawMessage `json:"new_values"`
	IPAddress   *string         `json:"ip_address"`
	UserAgent   *string         `json:"user_agent"`
	RequestID   *string         `json:"request_id"`
	Method      *string         `json:"method"`
	URL         *string         `json:"url"`
	StatusCode  *int            `json:"status_code"`
	CreatedAt   time.Time       `json:"created_at"`
}
