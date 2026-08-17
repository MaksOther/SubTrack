package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/MaksOther/subtrack/internal/model"
)

type StatsRepository struct {
	db *sql.DB
}

func NewStatsRepository(db *sql.DB) *StatsRepository {
	return &StatsRepository{db: db}
}

func (r *StatsRepository) Collect(ctx context.Context, from, to time.Time) (model.Stats, error) {
	var stats model.Stats

	const revenueQuery = `
		SELECT COALESCE(SUM(amount_cents), 0)
		FROM payments
		WHERE status = $1 AND created_at >= $2 AND created_at < $3`
	if err := r.db.QueryRowContext(ctx, revenueQuery, model.PaymentStatusSucceeded, from, to).
		Scan(&stats.TotalRevenueCents); err != nil {
		return model.Stats{}, err
	}

	const failedQuery = `
		SELECT COUNT(*)
		FROM payments
		WHERE status = $1 AND created_at >= $2 AND created_at < $3`
	if err := r.db.QueryRowContext(ctx, failedQuery, model.PaymentStatusFailed, from, to).
		Scan(&stats.FailedPayments); err != nil {
		return model.Stats{}, err
	}

	const activeQuery = `SELECT COUNT(*) FROM subscriptions WHERE status = $1`
	if err := r.db.QueryRowContext(ctx, activeQuery, model.SubscriptionStatusActive).
		Scan(&stats.ActiveSubscriptions); err != nil {
		return model.Stats{}, err
	}

	return stats, nil
}
