package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/google/uuid"
)

type SubscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, subscription *model.Subscription) error {
	const query = `
		INSERT INTO subscriptions (id, subscriber_id, plan_id, status, created_at)
		VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.ExecContext(ctx, query,
		subscription.ID, subscription.SubscriberID, subscription.PlanID,
		subscription.Status, subscription.CreatedAt)
	return err
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (model.Subscription, error) {
	const query = `
		SELECT id, subscriber_id, plan_id, status, created_at, canceled_at
		FROM subscriptions WHERE id = $1`
	var subscription model.Subscription
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&subscription.ID, &subscription.SubscriberID, &subscription.PlanID,
		&subscription.Status, &subscription.CreatedAt, &subscription.CanceledAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Subscription{}, model.ErrSubscriptionNotFound
	}
	if err != nil {
		return model.Subscription{}, err
	}
	return subscription, nil
}

func (r *SubscriptionRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status model.SubscriptionStatus) error {
	const query = `UPDATE subscriptions SET status = $2 WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id, status)
	return err
}
