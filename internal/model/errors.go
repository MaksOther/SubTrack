package model

import "errors"

var (
	ErrPlanNotFound         = errors.New("plan not found")
	ErrSubscriberNotFound   = errors.New("subscriber not found")
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrCouponNotFound       = errors.New("coupon not found")

	ErrInvalidRequestBody   = errors.New("invalid request body")
	ErrInvalidID            = errors.New("invalid id")
	ErrInvalidBillingPeriod = errors.New("invalid billing period")
	ErrInvalidName          = errors.New("name must not be empty")
	ErrInvalidPrice         = errors.New("price must be positive")
	ErrInvalidEmail         = errors.New("invalid email")
	ErrInvalidDiscount      = errors.New("discount percent must be between 1 and 100")
	ErrDuplicateCouponCode  = errors.New("coupon code already exists")
	ErrDuplicateEmail       = errors.New("subscriber email already exists")

	ErrCouponExpired        = errors.New("coupon is expired")
	ErrSubscriptionCanceled = errors.New("subscription is canceled")
)
