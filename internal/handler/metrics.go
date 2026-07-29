package handler

import (
	"log/slog"
	"net/http"

	"github.com/teledima-monitoring/collector-server/internal/model"
	"github.com/teledima-monitoring/collector-server/internal/repository"

	"github.com/labstack/echo/v5"
)

type MetricHandler struct {
	metricRepo    *repository.MetricRepository
	collectorRepo *repository.CollectorRepository
}

func NewMetricsHandler(metricRepo *repository.MetricRepository, collectorRepo *repository.CollectorRepository) *MetricHandler {
	return &MetricHandler{metricRepo: metricRepo, collectorRepo: collectorRepo}
}

// GetMetrics handles POST /metrics.
func (h *MetricHandler) GetMetrics(c *echo.Context) error {
	req := new(model.MetricsRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	if req.Filters == nil {
		req.Filters = make(map[string]string, 0)
	}

	ctx := c.Request().Context()
	collectors, err := h.collectorRepo.FindCollectorsByKind(ctx, req.Kind, req.Filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err)
	}

	collectorIDs := make([]int, len(collectors))
	for i, col := range collectors {
		collectorIDs[i] = col.ID
	}

	var metrics []model.MetricRow
	if req.MetricName != nil {
		metrics, err = h.metricRepo.FindMetricsByMetricName(ctx, collectorIDs, *req.MetricName, req.Start, req.End)

	} else {
		metrics, err = h.metricRepo.FindMetrics(ctx, collectorIDs, req.Start, req.End)
	}

	if err != nil {
		slog.Error("failed get metrics", "error", err)
		return c.JSON(http.StatusInternalServerError, err)
	}

	// Convert to API types
	apiMetrics := make([]model.MetricRow, len(metrics))
	for i, m := range metrics {
		apiMetrics[i] = model.MetricRow{
			CollectorID: m.CollectorID,
			Name:        m.Name,
			Value:       m.Value,
			Dt:          m.Dt,
		}
	}

	apiCollectors := make([]model.CollectorSummary, len(collectors))
	for i, col := range collectors {
		apiCollectors[i] = model.CollectorSummary{
			ID:     col.ID,
			Name:   col.Name,
			Labels: col.Labels,
		}
	}

	return c.JSON(http.StatusOK, model.MetricsResponse{
		Metrics:    apiMetrics,
		Collectors: apiCollectors,
	})
}
