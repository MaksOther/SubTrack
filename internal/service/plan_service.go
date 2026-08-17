package service

import (
	"context"
	"strings"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/google/uuid"
)

type PlanRepository interface {
	Create(ctx context.Context, plan *model.Plan) error
	List(ctx context.Context) ([]model.Plan, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Plan, error)
}

type PlanService struct {
	plans PlanRepository
}

func NewPlanService(plans PlanRepository) *PlanService {
	return &PlanService{plans: plans}
}

type CreatePlanInput struct {
	Name       string
	PriceCents int64
	Period     model.BillingPeriod
}

func (s *PlanService) Create(ctx context.Context, input CreatePlanInput) (model.Plan, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return model.Plan{}, model.ErrInvalidName
	}
	if input.PriceCents <= 0 {
		return model.Plan{}, model.ErrInvalidPrice
	}
	if !input.Period.Valid() {
		return model.Plan{}, model.ErrInvalidBillingPeriod
	}

	plan := model.Plan{
		ID:         uuid.New(),
		Name:       name,
		PriceCents: input.PriceCents,
		Period:     input.Period,
	}
	if err := s.plans.Create(ctx, &plan); err != nil {
		return model.Plan{}, err
	}
	return plan, nil
}

func (s *PlanService) List(ctx context.Context) ([]model.Plan, error) {
	return s.plans.List(ctx)
}
