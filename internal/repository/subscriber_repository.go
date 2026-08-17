package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type SubscriberRepository struct {
	db *sql.DB
}

func NewSubscriberRepository(db *sql.DB) *SubscriberRepository {
	return &SubscriberRepository{db: db}
}

func (r *SubscriberRepository) Create(ctx context.Context, subscriber *model.Subscriber) error {
	const query = `
		INSERT INTO subscribers (id, email, full_name, created_at)
		VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query,
		subscriber.ID, subscriber.Email, subscriber.FullName, subscriber.CreatedAt)

	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == uniqueViolation {
		return model.ErrDuplicateEmail
	}
	return err
}

func (r *SubscriberRepository) GetByID(ctx context.Context, id uuid.UUID) (model.Subscriber, error) {
	const query = `SELECT id, email, full_name, created_at FROM subscribers WHERE id = $1`
	var subscriber model.Subscriber
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&subscriber.ID, &subscriber.Email, &subscriber.FullName, &subscriber.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Subscriber{}, model.ErrSubscriberNotFound
	}
	if err != nil {
		return model.Subscriber{}, err
	}
	return subscriber, nil
}
