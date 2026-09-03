package service

import (
	"context"
	"fmt"
	"new-uptime-monitor/internal/domain"
	"new-uptime-monitor/internal/repository"
	"time"

	"github.com/google/uuid"
)

type TargetService struct {
	repo repository.TargetRepository
}

func NewTargetService(repo repository.TargetRepository) *TargetService {
	return &TargetService{repo: repo}
}

func (s *TargetService) CreateTarget(ctx context.Context, name, url string, interval int) (*domain.Target, error) {
	if name == "" {
		return nil, domain.ErrInvalidName
	}
	if url == "" {
		return nil, domain.ErrInvalidURL
	}
	if interval < 10 {
		return nil, fmt.Errorf("interval must be at least 10 seconds")
	}

	target := &domain.Target{
		ID:        uuid.New(),
		Name:      name,
		URL:       url,
		Interval:  interval,
		IsActive:  true,
		CreatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, target); err != nil {
		return nil, err
	}

	return target, nil
}

func (s *TargetService) GetTargets(ctx context.Context) ([]*domain.Target, error) {
	return s.repo.GetAll(ctx)
}

func (s *TargetService) DeleteTarget(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
