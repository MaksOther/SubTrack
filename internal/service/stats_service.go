package service

import (
	"context"
	"time"

	"github.com/MaksOther/subtrack/internal/model"
)

type StatsRepository interface {
	Collect(ctx context.Context, from, to time.Time) (model.Stats, error)
}

type StatsService struct {
	stats StatsRepository
	clock Clock
}

func NewStatsService(stats StatsRepository, clock Clock) *StatsService {
	return &StatsService{stats: stats, clock: clock}
}

func (s *StatsService) Collect(ctx context.Context, from, to time.Time) (model.Stats, error) {
	if from.IsZero() {
		from = time.Unix(0, 0).UTC()
	}
	if to.IsZero() {
		to = s.clock.Now()
	}
	return s.stats.Collect(ctx, from, to)
}
