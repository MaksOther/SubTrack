package model

import (
	"time"

	"github.com/google/uuid"
)

type SubscriptionStatus string

const (
	SubscriptionStatusActive   SubscriptionStatus = "active"
	SubscriptionStatusPastDue  SubscriptionStatus = "past_due"
	SubscriptionStatusCanceled SubscriptionStatus = "canceled"
)

type Subscription struct {
	ID           uuid.UUID          `json:"id"`
	SubscriberID uuid.UUID          `json:"subscriber_id"`
	PlanID       uuid.UUID          `json:"plan_id"`
	Status       SubscriptionStatus `json:"status"`
	CreatedAt    time.Time          `json:"created_at"`
	CanceledAt   *time.Time         `json:"canceled_at,omitempty"`
}
