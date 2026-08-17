package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/google/uuid"
)

type PaymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(ctx context.Context, payment *model.Payment) error {
	const query = `
		INSERT INTO payments
			(id, subscription_id, coupon_id, amount_cents, status, attempt_number, next_retry_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.ExecContext(ctx, query,
		payment.ID, payment.SubscriptionID, payment.CouponID, payment.AmountCents,
		payment.Status, payment.AttemptNumber, payment.NextRetryAt, payment.CreatedAt)
	return err
}

func (r *PaymentRepository) LastBySubscription(ctx context.Context, subscriptionID uuid.UUID) (model.Payment, error) {
	const query = `
		SELECT id, subscription_id, coupon_id, amount_cents, status, attempt_number, next_retry_at, created_at
		FROM payments
		WHERE subscription_id = $1
		ORDER BY attempt_number DESC, created_at DESC
		LIMIT 1`
	var payment model.Payment
	err := r.db.QueryRowContext(ctx, query, subscriptionID).Scan(
		&payment.ID, &payment.SubscriptionID, &payment.CouponID, &payment.AmountCents,
		&payment.Status, &payment.AttemptNumber, &payment.NextRetryAt, &payment.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Payment{}, nil
	}
	if err != nil {
		return model.Payment{}, err
	}
	return payment, nil
}
