// Package repository provides database access for collectors and metrics.
package repository

import (
	"context"

	"github.com/teledima-monitoring/collector-server/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CollectorRepository handles all database operations for collectors.
type CollectorRepository struct {
	pool *pgxpool.Pool
}

// NewCollectorRepository creates a new collector repository with a shared connection pool.
func NewCollectorRepository(pool *pgxpool.Pool) *CollectorRepository {
	return &CollectorRepository{pool: pool}
}

// ListActive returns all active collectors.
func (r *CollectorRepository) ListActive(ctx context.Context) ([]model.CollectorRow, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT id, name, kind, address, cron, labels FROM collectors WHERE active = true`,
	)
	if err != nil {
		return nil, err
	}

	configs, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.CollectorRow])
	if err != nil {
		return nil, err
	}

	return configs, nil
}

// Upsert inserts or updates a collector and returns the full row.
func (r *CollectorRepository) Upsert(ctx context.Context, config *model.CollectorConfig) (*model.CollectorRow, error) {
	row := r.pool.QueryRow(
		ctx,
		`INSERT INTO collectors(name, kind, address, cron, labels, active)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT(name) DO UPDATE SET
			address = excluded.address,
			cron = excluded.cron,
			active = excluded.active,
			labels = excluded.labels,
			update_dt = now()
		RETURNING id, name, kind, address, cron, labels`,
		config.Name, config.Kind, config.Address, config.Cron, config.Labels, true,
	)

	var result model.CollectorRow
	err := row.Scan(&result.ID, &result.Name, &result.Kind, &result.Address, &result.Cron, &result.Labels)
	return &result, err
}

// ListWithLastSuccess returns collectors with their last successful run time.
func (r *CollectorRepository) ListWithLastSuccess(ctx context.Context) ([]model.CollectorInfo, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT 
			c.name
			, c.kind
			, c.address
			, c.cron
			, c.active
			, c.labels
			, c.create_dt
			, CASE 
				WHEN c.active 
					THEN max(cr.dt) FILTER (WHERE nullIf(cr.exc, '') IS NULL)
				ELSE null
			END AS last_success_run
		 FROM collectors c
		 JOIN collectors_runs cr ON c.id = cr.collector_id
		 GROUP BY c.name, c.kind, c.address, c.cron, c.active, c.create_dt`,
	)
	if err != nil {
		return nil, err
	}

	collectors, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.CollectorInfo])
	if err != nil {
		return nil, err
	}

	return collectors, nil
}

// FindCollectorsByKind returns collectors matching the given kind and label filters.
func (r *CollectorRepository) FindCollectorsByKind(ctx context.Context, kind string, filters map[string]string) ([]model.CollectorSummary, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT c.id AS id, c.name AS name, c.labels AS labels
		 FROM collectors c
		 WHERE c.kind = $1 AND labels @> $2`,
		kind, filters,
	)
	if err != nil {
		return nil, err
	}

	collectors, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.CollectorSummary])
	if err != nil {
		return nil, err
	}

	return collectors, nil
}
