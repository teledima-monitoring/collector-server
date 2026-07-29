// handler package define the api handlers for application
package handler

import (
	"net/http"

	"github.com/teledima-monitoring/collector-server/internal/model"
	"github.com/teledima-monitoring/collector-server/internal/repository"
	"github.com/teledima-monitoring/collector-server/internal/service"

	"github.com/labstack/echo/v5"
)

// CollectorHandler holds dependencies for HTTP handlers.
type CollectorHandler struct {
	collectorRepo    *repository.CollectorRepository
	schedulerService *service.SchedulerService
}

// NewCollectorHandler creates a new API handler with injected services.
func NewCollectorHandler(
	collectorRepo *repository.CollectorRepository,
	schedulerService *service.SchedulerService,
) *CollectorHandler {
	return &CollectorHandler{
		collectorRepo:    collectorRepo,
		schedulerService: schedulerService,
	}
}

// InitCollector handles POST /collector/init.
func (h *CollectorHandler) InitCollector(c *echo.Context) error {
	var config model.CollectorConfig
	if err := c.Bind(&config); err != nil {
		return c.JSON(http.StatusInternalServerError, err)
	}

	newConfig, err := h.collectorRepo.Upsert(c.Request().Context(), &config)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err)
	}

	if err = h.schedulerService.AddJob(newConfig); err != nil {
		return c.JSON(http.StatusInternalServerError, err)
	}

	return c.NoContent(http.StatusOK)
}

// GetCollectors handles GET /collectors.
func (h *CollectorHandler) GetCollectors(c *echo.Context) error {
	collectors, err := h.collectorRepo.ListWithLastSuccess(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, collectors)
}
