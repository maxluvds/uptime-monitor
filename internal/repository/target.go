package repository

import (
	"context"
	"database/sql"
	"new-uptime-monitor/internal/domain"
	"time"

	"github.com/google/uuid"
)

type TargetRepository interface {
	Create(ctx context.Context, target *domain.Target) error
	GetAll(ctx context.Context) ([]*domain.Target, error)
	GetActive(ctx context.Context) ([]*domain.Target, error)
	UpdateLastCheck(ctx context.Context, id uuid.UUID, checkTime time.Time) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type targetRepository struct {
	db *sql.DB
}

func NewTargetRepository(db *sql.DB) TargetRepository {
	return &targetRepository{db: db}
}

func (r *targetRepository) Create(ctx context.Context, target *domain.Target) error {
	query := `INSERT INTO targets (id, name, url, interval, is_active, created_at)
              VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.db.ExecContext(ctx, query,
		target.ID,
		target.Name,
		target.URL,
		target.Interval,
		target.IsActive,
		target.CreatedAt,
	)
	return err
}

func (r *targetRepository) GetAll(ctx context.Context) ([]*domain.Target, error) {
	query := `SELECT id, name, url, interval, is_active, last_check_at, created_at 
              FROM targets`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []*domain.Target
	for rows.Next() {
		t := &domain.Target{}
		err := rows.Scan(
			&t.ID,
			&t.Name,
			&t.URL,
			&t.Interval,
			&t.IsActive,
			&t.LastCheckAt,
			&t.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		targets = append(targets, t)
	}
	return targets, nil
}

func (r *targetRepository) GetActive(ctx context.Context) ([]*domain.Target, error) {
	query := `SELECT id, name, url, interval, is_active, last_check_at, created_at 
              FROM targets WHERE is_active = true`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []*domain.Target
	for rows.Next() {
		t := &domain.Target{}
		err := rows.Scan(
			&t.ID,
			&t.Name,
			&t.URL,
			&t.Interval,
			&t.IsActive,
			&t.LastCheckAt,
			&t.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		targets = append(targets, t)
	}
	return targets, nil
}

func (r *targetRepository) UpdateLastCheck(ctx context.Context, id uuid.UUID, checkTime time.Time) error {
	query := `UPDATE targets SET last_check_at = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, checkTime, id)
	return err
}

func (r *targetRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM targets WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
