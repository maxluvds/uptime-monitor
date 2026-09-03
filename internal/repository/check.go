package repository

import (
	"context"
	"database/sql"
	"new-uptime-monitor/internal/domain"
)

type CheckRepository interface {
	Create(ctx context.Context, check *domain.Check) error
}

type checkRepository struct {
	db *sql.DB
}

func NewCheckRepository(db *sql.DB) CheckRepository {
	return &checkRepository{db: db}
}

func (r *checkRepository) Create(ctx context.Context, check *domain.Check) error {
	query := `INSERT INTO checks (id, target_id, status, status_code, response_time, error_msg, checked_at)
              VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.ExecContext(ctx, query,
		check.ID,
		check.TargetID,
		check.Status,
		check.StatusCode,
		check.ResponseTime,
		check.ErrorMsg,
		check.CheckedAt,
	)
	return err
}
