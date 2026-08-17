package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/google/uuid"
)

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time { return c.now }

type fakePaymentRepo struct {
	payments []model.Payment
}

func (r *fakePaymentRepo) Create(_ context.Context, payment *model.Payment) error {
	r.payments = append(r.payments, *payment)
	return nil
}

func (r *fakePaymentRepo) LastBySubscription(_ context.Context, subscriptionID uuid.UUID) (model.Payment, error) {
	var last model.Payment
	for _, payment := range r.payments {
		if payment.SubscriptionID != subscriptionID {
			continue
		}
		if payment.AttemptNumber >= last.AttemptNumber {
			last = payment
		}
	}
	return last, nil
}

type fakeSubscriptionRepo struct {
	subscription model.Subscription
	statuses     []model.SubscriptionStatus
}

func (r *fakeSubscriptionRepo) Create(_ context.Context, _ *model.Subscription) error { return nil }

func (r *fakeSubscriptionRepo) GetByID(_ context.Context, _ uuid.UUID) (model.Subscription, error) {
	return r.subscription, nil
}

func (r *fakeSubscriptionRepo) UpdateStatus(_ context.Context, _ uuid.UUID, status model.SubscriptionStatus) error {
	r.subscription.Status = status
	r.statuses = append(r.statuses, status)
	return nil
}

type fakePlanRepo struct {
	plan model.Plan
}

func (r *fakePlanRepo) Create(_ context.Context, _ *model.Plan) error       { return nil }
func (r *fakePlanRepo) List(_ context.Context) ([]model.Plan, error)        { return nil, nil }
func (r *fakePlanRepo) GetByID(_ context.Context, _ uuid.UUID) (model.Plan, error) {
	return r.plan, nil
}

type fakeCouponRepo struct {
	coupon model.Coupon
	found  bool
}

func (r *fakeCouponRepo) Create(_ context.Context, _ *model.Coupon) error { return nil }
func (r *fakeCouponRepo) GetByCode(_ context.Context, _ string) (model.Coupon, error) {
	if !r.found {
		return model.Coupon{}, model.ErrCouponNotFound
	}
	return r.coupon, nil
}

func newPaymentService(charger Charger, subscription model.Subscription, plan model.Plan) (*PaymentService, *fakePaymentRepo, *fakeSubscriptionRepo) {
	payments := &fakePaymentRepo{}
	subscriptions := &fakeSubscriptionRepo{subscription: subscription}
	plans := &fakePlanRepo{plan: plan}
	coupons := &fakeCouponRepo{}
	clock := fixedClock{now: time.Date(2026, 8, 17, 12, 0, 0, 0, time.UTC)}

	svc := NewPaymentService(payments, subscriptions, plans, coupons, clock, charger, 24*time.Hour)
	return svc, payments, subscriptions
}

func activeSubscription() model.Subscription {
	return model.Subscription{
		ID:           uuid.New(),
		SubscriberID: uuid.New(),
		PlanID:       uuid.New(),
		Status:       model.SubscriptionStatusActive,
	}
}

func standardPlan() model.Plan {
	return model.Plan{ID: uuid.New(), Name: "Pro", PriceCents: 1000, Period: model.BillingPeriodMonthly}
}

func TestChargeSuccessKeepsSubscriptionActive(t *testing.T) {
	svc, _, subscriptions := newPaymentService(StaticCharger{Succeed: true}, activeSubscription(), standardPlan())

	payment, err := svc.Charge(context.Background(), ChargeInput{SubscriptionID: subscriptions.subscription.ID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if payment.Status != model.PaymentStatusSucceeded {
		t.Fatalf("expected succeeded, got %s", payment.Status)
	}
	if payment.AttemptNumber != 1 {
		t.Fatalf("expected attempt 1, got %d", payment.AttemptNumber)
	}
	if payment.NextRetryAt != nil {
		t.Fatal("expected no retry on success")
	}
	if subscriptions.subscription.Status != model.SubscriptionStatusActive {
		t.Fatalf("expected active, got %s", subscriptions.subscription.Status)
	}
}

func TestChargeFailureSchedulesRetryAndMarksPastDue(t *testing.T) {
	svc, _, subscriptions := newPaymentService(StaticCharger{Succeed: false}, activeSubscription(), standardPlan())

	payment, err := svc.Charge(context.Background(), ChargeInput{SubscriptionID: subscriptions.subscription.ID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if payment.Status != model.PaymentStatusFailed {
		t.Fatalf("expected failed, got %s", payment.Status)
	}
	if payment.NextRetryAt == nil {
		t.Fatal("expected retry to be scheduled")
	}
	expected := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	if !payment.NextRetryAt.Equal(expected) {
		t.Fatalf("expected retry at %s, got %s", expected, payment.NextRetryAt)
	}
	if subscriptions.subscription.Status != model.SubscriptionStatusPastDue {
		t.Fatalf("expected past_due, got %s", subscriptions.subscription.Status)
	}
}

func TestChargeCancelsAfterThirdFailure(t *testing.T) {
	svc, _, subscriptions := newPaymentService(StaticCharger{Succeed: false}, activeSubscription(), standardPlan())
	id := subscriptions.subscription.ID

	for attempt := 1; attempt <= model.MaxPaymentAttempts; attempt++ {
		payment, err := svc.Charge(context.Background(), ChargeInput{SubscriptionID: id})
		if err != nil {
			t.Fatalf("attempt %d: unexpected error: %v", attempt, err)
		}
		if payment.AttemptNumber != attempt {
			t.Fatalf("expected attempt %d, got %d", attempt, payment.AttemptNumber)
		}
	}

	if subscriptions.subscription.Status != model.SubscriptionStatusCanceled {
		t.Fatalf("expected canceled after 3 failures, got %s", subscriptions.subscription.Status)
	}
}

func TestChargeRejectsFourthAttemptAfterCancellation(t *testing.T) {
	svc, _, subscriptions := newPaymentService(StaticCharger{Succeed: false}, activeSubscription(), standardPlan())
	id := subscriptions.subscription.ID

	for attempt := 1; attempt <= model.MaxPaymentAttempts; attempt++ {
		if _, err := svc.Charge(context.Background(), ChargeInput{SubscriptionID: id}); err != nil {
			t.Fatalf("attempt %d: unexpected error: %v", attempt, err)
		}
	}

	_, err := svc.Charge(context.Background(), ChargeInput{SubscriptionID: id})
	if !errors.Is(err, model.ErrSubscriptionCanceled) {
		t.Fatalf("expected ErrSubscriptionCanceled, got %v", err)
	}
}

func TestChargeRejectsCanceledSubscription(t *testing.T) {
	subscription := activeSubscription()
	subscription.Status = model.SubscriptionStatusCanceled
	svc, _, subscriptions := newPaymentService(StaticCharger{Succeed: true}, subscription, standardPlan())

	_, err := svc.Charge(context.Background(), ChargeInput{SubscriptionID: subscriptions.subscription.ID})
	if !errors.Is(err, model.ErrSubscriptionCanceled) {
		t.Fatalf("expected ErrSubscriptionCanceled, got %v", err)
	}
}

func TestChargeAppliesCouponDiscount(t *testing.T) {
	svc, payments, subscriptions := newPaymentService(StaticCharger{Succeed: true}, activeSubscription(), standardPlan())
	coupons := svc.coupons.(*fakeCouponRepo)
	coupons.found = true
	coupons.coupon = model.Coupon{
		ID:              uuid.New(),
		Code:            "HALF",
		DiscountPercent: 50,
		ExpiresAt:       time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	payment, err := svc.Charge(context.Background(), ChargeInput{
		SubscriptionID: subscriptions.subscription.ID,
		CouponCode:     "half",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if payment.AmountCents != 500 {
		t.Fatalf("expected discounted amount 500, got %d", payment.AmountCents)
	}
	if payment.CouponID == nil {
		t.Fatal("expected coupon id to be recorded")
	}
	if len(payments.payments) != 1 {
		t.Fatalf("expected 1 payment recorded, got %d", len(payments.payments))
	}
}
