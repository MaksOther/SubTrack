package service

import (
	"context"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, subscription *model.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (model.Subscription, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status model.SubscriptionStatus) error
}

type SubscriptionService struct {
	subscriptions SubscriptionRepository
	subscribers   SubscriberRepository
	plans         PlanRepository
	clock         Clock
}

func NewSubscriptionService(
	subscriptions SubscriptionRepository,
	subscribers SubscriberRepository,
	plans PlanRepository,
	clock Clock,
) *SubscriptionService {
	return &SubscriptionService{
		subscriptions: subscriptions,
		subscribers:   subscribers,
		plans:         plans,
		clock:         clock,
	}
}

type CreateSubscriptionInput struct {
	SubscriberID uuid.UUID
	PlanID       uuid.UUID
}

func (s *SubscriptionService) Create(ctx context.Context, input CreateSubscriptionInput) (model.Subscription, error) {
	if _, err := s.subscribers.GetByID(ctx, input.SubscriberID); err != nil {
		return model.Subscription{}, err
	}
	if _, err := s.plans.GetByID(ctx, input.PlanID); err != nil {
		return model.Subscription{}, err
	}

	subscription := model.Subscription{
		ID:           uuid.New(),
		SubscriberID: input.SubscriberID,
		PlanID:       input.PlanID,
		Status:       model.SubscriptionStatusActive,
		CreatedAt:    s.clock.Now(),
	}
	if err := s.subscriptions.Create(ctx, &subscription); err != nil {
		return model.Subscription{}, err
	}
	return subscription, nil
}

func (s *SubscriptionService) GetByID(ctx context.Context, id uuid.UUID) (model.Subscription, error) {
	return s.subscriptions.GetByID(ctx, id)
}
