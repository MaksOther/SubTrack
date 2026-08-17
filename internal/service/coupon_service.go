package service

import (
	"context"
	"strings"
	"time"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/google/uuid"
)

type CouponRepository interface {
	Create(ctx context.Context, coupon *model.Coupon) error
	GetByCode(ctx context.Context, code string) (model.Coupon, error)
}

type CouponService struct {
	coupons CouponRepository
	clock   Clock
}

func NewCouponService(coupons CouponRepository, clock Clock) *CouponService {
	return &CouponService{coupons: coupons, clock: clock}
}

func normalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

type CreateCouponInput struct {
	Code            string
	DiscountPercent int
	ExpiresAt       time.Time
}

func (s *CouponService) Create(ctx context.Context, input CreateCouponInput) (model.Coupon, error) {
	code := normalizeCode(input.Code)
	if code == "" {
		return model.Coupon{}, model.ErrInvalidName
	}
	if input.DiscountPercent < 1 || input.DiscountPercent > 100 {
		return model.Coupon{}, model.ErrInvalidDiscount
	}

	coupon := model.Coupon{
		ID:              uuid.New(),
		Code:            code,
		DiscountPercent: input.DiscountPercent,
		ExpiresAt:       input.ExpiresAt,
		CreatedAt:       s.clock.Now(),
	}
	if err := s.coupons.Create(ctx, &coupon); err != nil {
		return model.Coupon{}, err
	}
	return coupon, nil
}

type ApplyCouponResult struct {
	Coupon          model.Coupon `json:"coupon"`
	OriginalCents   int64        `json:"original_cents"`
	DiscountedCents int64        `json:"discounted_cents"`
}

func (s *CouponService) Apply(ctx context.Context, code string, amountCents int64) (ApplyCouponResult, error) {
	coupon, err := s.coupons.GetByCode(ctx, normalizeCode(code))
	if err != nil {
		return ApplyCouponResult{}, err
	}
	if coupon.IsExpired(s.clock.Now()) {
		return ApplyCouponResult{}, model.ErrCouponExpired
	}

	return ApplyCouponResult{
		Coupon:          coupon,
		OriginalCents:   amountCents,
		DiscountedCents: coupon.Apply(amountCents),
	}, nil
}
