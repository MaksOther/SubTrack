package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/google/uuid"
)

type PlanRepository struct {
	db *sql.DB
}

func NewPlanRepository(db *sql.DB) *PlanRepository {
	return &PlanRepository{db: db}
}

func (r *PlanRepository) Create(ctx context.Context, plan *model.Plan) error {
	const query = `
		INSERT INTO plans (id, name, price_cents, period)
		VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query, plan.ID, plan.Name, plan.PriceCents, plan.Period)
	return err
}

func (r *PlanRepository) List(ctx context.Context) ([]model.Plan, error) {
	const query = `SELECT id, name, price_cents, period FROM plans ORDER BY name`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	plans := make([]model.Plan, 0)
	for rows.Next() {
		var plan model.Plan
		if err := rows.Scan(&plan.ID, &plan.Name, &plan.PriceCents, &plan.Period); err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	return plans, rows.Err()
}

func (r *PlanRepository) GetByID(ctx context.Context, id uuid.UUID) (model.Plan, error) {
	const query = `SELECT id, name, price_cents, period FROM plans WHERE id = $1`
	var plan model.Plan
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&plan.ID, &plan.Name, &plan.PriceCents, &plan.Period)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Plan{}, model.ErrPlanNotFound
	}
	if err != nil {
		return model.Plan{}, err
	}
	return plan, nil
}
