package product

import "time"

type Product struct {
	ID            string    `keeper:"id"`
	Code          string    `keeper:"unique"`
	Name          string    `keeper:"index"`
	Category      string    `keeper:"index"`
	Description   string
	PriceCentavos int64
	IsAvailable   bool
	IsArchived    bool
	CreatedAt     time.Time `keeper:"ordered"`
	UpdatedAt     time.Time
}
