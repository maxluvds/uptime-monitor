package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"new-uptime-monitor/internal/domain"
	"new-uptime-monitor/internal/repository"
	"time"

	"github.com/google/uuid"
)

type CheckService struct {
	targetRepo repository.TargetRepository
	checkRepo  repository.CheckRepository
	httpClient *http.Client
}

func NewCheckService(
	targetRepo repository.TargetRepository,
	checkRepo repository.CheckRepository,
) *CheckService {
	return &CheckService{
		targetRepo: targetRepo,
		checkRepo:  checkRepo,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *CheckService) Check(ctx context.Context, targetID uuid.UUID, url string) error {
	start := time.Now()

	resp, err := s.httpClient.Get(url)
	duration := time.Since(start).Milliseconds()

	check := &domain.Check{
		ID:           uuid.New(),
		TargetID:     targetID,
		CheckedAt:    time.Now(),
		ResponseTime: duration,
	}

	if err != nil {
		check.Status = "DOWN"
		errMsg := err.Error()
		check.ErrorMsg = &errMsg
	} else {
		defer resp.Body.Close()
		io.Copy(io.Discard, resp.Body)

		check.StatusCode = resp.StatusCode
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			check.Status = "UP"
		} else {
			check.Status = "DOWN"
			errMsg := fmt.Sprintf("HTTP %d", resp.StatusCode)
			check.ErrorMsg = &errMsg
		}
	}

	if err := s.checkRepo.Create(ctx, check); err != nil {
		return err
	}

	return s.targetRepo.UpdateLastCheck(ctx, targetID, check.CheckedAt)
}
