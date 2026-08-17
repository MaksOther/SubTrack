package model

import "github.com/google/uuid"

type BillingPeriod string

const (
	BillingPeriodMonthly BillingPeriod = "monthly"
	BillingPeriodYearly  BillingPeriod = "yearly"
)

func (p BillingPeriod) Valid() bool {
	return p == BillingPeriodMonthly || p == BillingPeriodYearly
}

type Plan struct {
	ID         uuid.UUID     `json:"id"`
	Name       string        `json:"name"`
	PriceCents int64         `json:"price_cents"`
	Period     BillingPeriod `json:"period"`
}
