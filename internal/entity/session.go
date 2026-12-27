package entity

import "time"

type Session struct {
	ID           string    `json:"id" example:"b057e4f9-591e-464b-902e-5d89f7093696"`
	UserID       string    `json:"user_id" example:"b057e4f9-591e-464b-902e-5d89f7093696"`
	DeviceID     string    `json:"device_id" example:"b057e4f9-591e-464b-902e-5d89f7093696"`
	DeviceName   string    `json:"device_name" example:"iPhone 15"`
	DeviceType   string    `json:"device_type" example:"ios"`
	IpAddress    string    `json:"ip_address"`
	UserAgent    string    `json:"user_agent"`
	CreatedAt    time.Time `json:"created_at" example:"2026-12-14T00:00:00Z"`
	LastActiveAt time.Time `json:"last_active_at" example:"2026-12-14T00:00:00Z"`
	ExpiresAt    time.Time `json:"expires_at" example:"2026-12-14T00:00:00Z"`
	RevokedAt    time.Time `json:"revoked_at" example:"2026-12-14T00:00:00Z"`
	RevokeReason string    `json:"revoke_reason" example:"v"`
}
