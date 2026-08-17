package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MaksOther/subtrack/internal/model"
)

func newCouponService(clockTime time.Time) (*CouponService, *fakeCouponRepo) {
	repo := &fakeCouponRepo{}
	svc := NewCouponService(repo, fixedClock{now: clockTime})
	return svc, repo
}

func TestCreateCouponNormalizesCode(t *testing.T) {
	svc, _ := newCouponService(time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC))

	coupon, err := svc.Create(context.Background(), CreateCouponInput{
		Code:            "  save20 ",
		DiscountPercent: 20,
		ExpiresAt:       time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if coupon.Code != "SAVE20" {
		t.Fatalf("expected normalized code SAVE20, got %s", coupon.Code)
	}
}

func TestCreateCouponRejectsInvalidDiscount(t *testing.T) {
	svc, _ := newCouponService(time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC))

	for _, discount := range []int{0, -5, 101} {
		_, err := svc.Create(context.Background(), CreateCouponInput{Code: "X", DiscountPercent: discount})
		if !errors.Is(err, model.ErrInvalidDiscount) {
			t.Fatalf("discount %d: expected ErrInvalidDiscount, got %v", discount, err)
		}
	}
}

func TestApplyCouponReturnsDiscountedAmount(t *testing.T) {
	now := time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC)
	svc, repo := newCouponService(now)
	repo.found = true
	repo.coupon = model.Coupon{
		Code:            "SAVE25",
		DiscountPercent: 25,
		ExpiresAt:       now.Add(48 * time.Hour),
	}

	result, err := svc.Apply(context.Background(), "save25", 2000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.OriginalCents != 2000 {
		t.Fatalf("expected original 2000, got %d", result.OriginalCents)
	}
	if result.DiscountedCents != 1500 {
		t.Fatalf("expected discounted 1500, got %d", result.DiscountedCents)
	}
}

func TestApplyCouponRejectsExpired(t *testing.T) {
	now := time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC)
	svc, repo := newCouponService(now)
	repo.found = true
	repo.coupon = model.Coupon{
		Code:            "OLD",
		DiscountPercent: 10,
		ExpiresAt:       now.Add(-1 * time.Hour),
	}

	_, err := svc.Apply(context.Background(), "OLD", 1000)
	if !errors.Is(err, model.ErrCouponExpired) {
		t.Fatalf("expected ErrCouponExpired, got %v", err)
	}
}

func TestApplyCouponMissing(t *testing.T) {
	svc, _ := newCouponService(time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC))

	_, err := svc.Apply(context.Background(), "NOPE", 1000)
	if !errors.Is(err, model.ErrCouponNotFound) {
		t.Fatalf("expected ErrCouponNotFound, got %v", err)
	}
}
