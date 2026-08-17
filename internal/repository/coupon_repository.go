package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/lib/pq"
)

type CouponRepository struct {
	db *sql.DB
}

func NewCouponRepository(db *sql.DB) *CouponRepository {
	return &CouponRepository{db: db}
}

func (r *CouponRepository) Create(ctx context.Context, coupon *model.Coupon) error {
	const query = `
		INSERT INTO coupons (id, code, discount_percent, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.ExecContext(ctx, query,
		coupon.ID, coupon.Code, coupon.DiscountPercent, coupon.ExpiresAt, coupon.CreatedAt)

	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == uniqueViolation {
		return model.ErrDuplicateCouponCode
	}
	return err
}

func (r *CouponRepository) GetByCode(ctx context.Context, code string) (model.Coupon, error) {
	const query = `
		SELECT id, code, discount_percent, expires_at, created_at
		FROM coupons WHERE code = $1`
	var coupon model.Coupon
	err := r.db.QueryRowContext(ctx, query, code).Scan(
		&coupon.ID, &coupon.Code, &coupon.DiscountPercent, &coupon.ExpiresAt, &coupon.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Coupon{}, model.ErrCouponNotFound
	}
	if err != nil {
		return model.Coupon{}, err
	}
	return coupon, nil
}
