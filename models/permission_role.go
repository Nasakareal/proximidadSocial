package models

import "time"

type PermissionRole struct {
	PermissionID int64     `json:"permission_id"`
	RoleID       int64     `json:"role_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
