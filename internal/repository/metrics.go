package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/teledima-monitoring/collector-server/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MetricRepository handles all database operations for metrics.
type MetricRepository struct {
	pool       *pgxpool.Pool
	httpClient *http.Client
}

// NewMetricRepository creates a new metric repository with a shared connection pool.
func NewMetricRepository(pool *pgxpool.Pool, httpClient *http.Client) *MetricRepository {
	return &MetricRepository{pool: pool, httpClient: httpClient}
}

// FindMetricsByMetricName returns metrics for the given collector ids within a time range.
func (r *MetricRepository) FindMetrics(ctx context.Context, collectorIDs []int, start, end time.Time) ([]model.MetricRow, error) {
	if len(collectorIDs) == 0 {
		return []model.MetricRow{}, nil
	}

	rows, err := r.pool.Query(
		ctx,
		`SELECT 
			m.collector_id  AS collector_id
			, m.name        AS metric_name
			, m.value       AS metric_value
			, m.dt          AS dt
		 FROM metrics m
		 WHERE
		 	m.collector_id = ANY($1)
			AND m.dt BETWEEN $2 AND $3
		 ORDER BY dt`,
		collectorIDs, start, end,
	)
	if err != nil {
		return nil, err
	}

	metrics, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.MetricRow])
	if err != nil {
		return nil, err
	}

	return metrics, nil
}

// FindMetricsByMetricName returns metrics for the given collector ids within a time range.
func (r *MetricRepository) FindMetricsByMetricName(ctx context.Context, collectorIDs []int, metricName string, start, end time.Time) ([]model.MetricRow, error) {
	if len(collectorIDs) == 0 {
		return []model.MetricRow{}, nil
	}

	rows, err := r.pool.Query(
		ctx,
		`SELECT 
			m.collector_id  AS collector_id
			, m.name        AS metric_name
			, m.value       AS metric_value
			, m.dt          AS dt
		 FROM metrics m
		 WHERE
		 	m.collector_id = ANY($1)
			AND m.name = $2
			AND m.dt BETWEEN $3 AND $4
		 ORDER BY dt`,
		collectorIDs, metricName, start, end,
	)
	if err != nil {
		return nil, err
	}

	metrics, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.MetricRow])
	if err != nil {
		return nil, err
	}

	return metrics, nil
}

// SaveMetrics inserts metrics and a run record in a single transaction.
func (r *MetricRepository) SaveMetrics(ctx context.Context, collectorID int, data map[string]any, errMsg *string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}

	for k, v := range data {
		_, err = tx.Exec(
			ctx,
			`INSERT INTO metrics(collector_id, name, value) VALUES ($1, $2, $3)`,
			collectorID, k, v,
		)
		if err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
	}

	var excVal any
	if errMsg != nil {
		excVal = *errMsg
	} else {
		excVal = ""
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO collectors_runs(collector_id, exc) VALUES ($1, $2)`,
		collectorID, excVal,
	)
	if err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	return tx.Commit(ctx)
}

// FetchMetrics performs an HTTP GET to the collector's address and returns parsed data.
func (r *MetricRepository) FetchMetrics(ctx context.Context, address string) (map[string]any, *string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		errMsg := err.Error()
		return nil, &errMsg, nil
	}
	defer resp.Body.Close() // nolint: errcheck

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		errMsg := err.Error()
		return nil, &errMsg, nil
	}

	var data map[string]any
	if err = json.Unmarshal(body, &data); err != nil {
		errMsg := err.Error()
		return nil, &errMsg, nil
	}

	return data, nil, nil
}
