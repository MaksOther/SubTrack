package model

type Stats struct {
	TotalRevenueCents   int64 `json:"total_revenue_cents"`
	ActiveSubscriptions int64 `json:"active_subscriptions"`
	FailedPayments      int64 `json:"failed_payments"`
}
