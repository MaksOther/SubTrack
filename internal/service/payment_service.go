package service

import (
	"context"
	"time"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/google/uuid"
)

type PaymentRepository interface {
	Create(ctx context.Context, payment *model.Payment) error
	LastBySubscription(ctx context.Context, subscriptionID uuid.UUID) (model.Payment, error)
}

type PaymentService struct {
	payments      PaymentRepository
	subscriptions SubscriptionRepository
	plans         PlanRepository
	coupons       CouponRepository
	clock         Clock
	charger       Charger
	retryInterval time.Duration
}

func NewPaymentService(
	payments PaymentRepository,
	subscriptions SubscriptionRepository,
	plans PlanRepository,
	coupons CouponRepository,
	clock Clock,
	charger Charger,
	retryInterval time.Duration,
) *PaymentService {
	return &PaymentService{
		payments:      payments,
		subscriptions: subscriptions,
		plans:         plans,
		coupons:       coupons,
		clock:         clock,
		charger:       charger,
		retryInterval: retryInterval,
	}
}

type ChargeInput struct {
	SubscriptionID uuid.UUID
	CouponCode     string
}

func (s *PaymentService) Charge(ctx context.Context, input ChargeInput) (model.Payment, error) {
	subscription, err := s.subscriptions.GetByID(ctx, input.SubscriptionID)
	if err != nil {
		return model.Payment{}, err
	}
	if subscription.Status == model.SubscriptionStatusCanceled {
		return model.Payment{}, model.ErrSubscriptionCanceled
	}

	plan, err := s.plans.GetByID(ctx, subscription.PlanID)
	if err != nil {
		return model.Payment{}, err
	}

	amount, couponID, err := s.resolveAmount(ctx, plan.PriceCents, input.CouponCode)
	if err != nil {
		return model.Payment{}, err
	}

	attempt, err := s.nextAttemptNumber(ctx, input.SubscriptionID)
	if err != nil {
		return model.Payment{}, err
	}

	now := s.clock.Now()
	payment := model.Payment{
		ID:             uuid.New(),
		SubscriptionID: input.SubscriptionID,
		CouponID:       couponID,
		AmountCents:    amount,
		AttemptNumber:  attempt,
		CreatedAt:      now,
	}

	if s.charger.Charge(amount) {
		payment.Status = model.PaymentStatusSucceeded
		if err := s.finalize(ctx, &payment, model.SubscriptionStatusActive); err != nil {
			return model.Payment{}, err
		}
		return payment, nil
	}

	payment.Status = model.PaymentStatusFailed
	nextStatus := model.SubscriptionStatusPastDue
	if attempt >= model.MaxPaymentAttempts {
		nextStatus = model.SubscriptionStatusCanceled
	} else {
		retryAt := now.Add(s.retryInterval)
		payment.NextRetryAt = &retryAt
	}

	if err := s.finalize(ctx, &payment, nextStatus); err != nil {
		return model.Payment{}, err
	}
	return payment, nil
}

func (s *PaymentService) resolveAmount(ctx context.Context, priceCents int64, couponCode string) (int64, *uuid.UUID, error) {
	if couponCode == "" {
		return priceCents, nil, nil
	}

	coupon, err := s.coupons.GetByCode(ctx, normalizeCode(couponCode))
	if err != nil {
		return 0, nil, err
	}
	if coupon.IsExpired(s.clock.Now()) {
		return 0, nil, model.ErrCouponExpired
	}

	id := coupon.ID
	return coupon.Apply(priceCents), &id, nil
}

func (s *PaymentService) nextAttemptNumber(ctx context.Context, subscriptionID uuid.UUID) (int, error) {
	last, err := s.payments.LastBySubscription(ctx, subscriptionID)
	if err != nil {
		return 0, err
	}

	if last.ID == uuid.Nil || last.Status == model.PaymentStatusSucceeded {
		return 1, nil
	}
	return last.AttemptNumber + 1, nil
}

func (s *PaymentService) finalize(ctx context.Context, payment *model.Payment, status model.SubscriptionStatus) error {
	if err := s.payments.Create(ctx, payment); err != nil {
		return err
	}
	return s.subscriptions.UpdateStatus(ctx, payment.SubscriptionID, status)
}
