package model

import "time"

// MetricRow represents a single metric row from the DB.
type MetricRow struct {
	CollectorID int       `db:"collector_id" json:"collectorId"`
	Name        string    `db:"metric_name"  json:"name"`
	Value       float64   `db:"metric_value" json:"value"`
	Dt          time.Time `db:"dt"           json:"dt"`
}

// MetricsRequest represents the body of a metrics query request.
type MetricsRequest struct {
	Kind       string            `json:"kind"`
	Start      time.Time         `json:"start"`
	End        time.Time         `json:"end"`
	MetricName *string           `json:"metricName"`
	Filters    map[string]string `json:"filters"`
}

// MetricsResponse is the response body for metrics queries.
type MetricsResponse struct {
	Metrics    []MetricRow        `json:"metrics"`
	Collectors []CollectorSummary `json:"collectors"`
}
