package service

import (
	"context"
	"strings"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/google/uuid"
)

type SubscriberRepository interface {
	Create(ctx context.Context, subscriber *model.Subscriber) error
	GetByID(ctx context.Context, id uuid.UUID) (model.Subscriber, error)
}

type SubscriberService struct {
	subscribers SubscriberRepository
	clock       Clock
}

func NewSubscriberService(subscribers SubscriberRepository, clock Clock) *SubscriberService {
	return &SubscriberService{subscribers: subscribers, clock: clock}
}

type CreateSubscriberInput struct {
	Email    string
	FullName string
}

func (s *SubscriberService) Create(ctx context.Context, input CreateSubscriberInput) (model.Subscriber, error) {
	email := strings.TrimSpace(strings.ToLower(input.Email))
	if !strings.Contains(email, "@") || strings.HasPrefix(email, "@") || strings.HasSuffix(email, "@") {
		return model.Subscriber{}, model.ErrInvalidEmail
	}

	subscriber := model.Subscriber{
		ID:        uuid.New(),
		Email:     email,
		FullName:  strings.TrimSpace(input.FullName),
		CreatedAt: s.clock.Now(),
	}
	if err := s.subscribers.Create(ctx, &subscriber); err != nil {
		return model.Subscriber{}, err
	}
	return subscriber, nil
}
