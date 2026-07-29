package model

import "time"

// CollectorConfig represents a collector without its DB id.
type CollectorConfig struct {
	Name    string            `db:"name"`
	Kind    string            `db:"kind"`
	Address string            `db:"address"`
	Cron    string            `db:"cron"`
	Labels  map[string]string `db:"labels"`
}

// CollectorRow represents a full collector row from the DB.
type CollectorRow struct {
	ID      int               `db:"id"`
	Name    string            `db:"name"`
	Kind    string            `db:"kind"`
	Address string            `db:"address"`
	Cron    string            `db:"cron"`
	Labels  map[string]string `db:"labels"`
}

// CollectorInfo is returned by the public API.
type CollectorInfo struct {
	Name           string              `json:"name"`
	Kind           string              `json:"kind"`
	Address        string              `json:"address"`
	Cron           string              `json:"cron"`
	Active         bool                `json:"active"`
	Labels         []map[string]string `json:"labels"`
	CreateDt       time.Time           `json:"createDt"`
	LastSuccessRun *time.Time          `json:"lastSuccessRun"`
}

// CollectorSummary represents a collector with id and labels for API responses.
type CollectorSummary struct {
	ID     int               `db:"id"`
	Name   string            `db:"name"`
	Labels map[string]string `db:"labels"`
}
