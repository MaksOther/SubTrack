package model

import (
	"time"

	"github.com/google/uuid"
)

type Coupon struct {
	ID              uuid.UUID `json:"id"`
	Code            string    `json:"code"`
	DiscountPercent int       `json:"discount_percent"`
	ExpiresAt       time.Time `json:"expires_at"`
	CreatedAt       time.Time `json:"created_at"`
}

func (c Coupon) IsExpired(now time.Time) bool {
	return now.After(c.ExpiresAt)
}

func (c Coupon) Apply(amountCents int64) int64 {
	discount := amountCents * int64(c.DiscountPercent) / 100
	return amountCents - discount
}
