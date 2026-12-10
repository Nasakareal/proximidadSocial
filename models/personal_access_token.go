package models

import "time"

type PersonalAccessToken struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Name       string     `json:"name"`
	Token      string     `json:"-"`
	DeviceID   string     `json:"device_id"`
	Platform   string     `json:"platform"`
	AppVersion *string    `json:"app_version"`
	IPAddress  *string    `json:"-"`
	UserAgent  *string    `json:"-"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
