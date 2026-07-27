package model

import "time"

const (
	StatusProvisioning = "provisioning"
	StatusActive       = "active"
	StatusFailed       = "failed"
	StatusDisabled     = "disabled"
)

type Tenant struct {
	ID           string    `keeper:"id"`
	Slug         string    `keeper:"unique"`
	BusinessName string    `keeper:"index"`
	DatabasePath string    `keeper:"unique"`
	Status       string    `keeper:"index"`
	CreatedAt    time.Time `keeper:"ordered"`
	UpdatedAt    time.Time
}
