package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/teledima-monitoring/collector-server/internal/model"
	"github.com/teledima-monitoring/collector-server/internal/repository"

	"github.com/go-co-op/gocron/v2"
)

// SchedulerService wraps gocron with collector-specific scheduling logic.
type SchedulerService struct {
	scheduler     gocron.Scheduler
	metricRepo    *repository.MetricRepository
	collectorRepo *repository.CollectorRepository
}

// NewSchedulerService creates a new scheduler service.
func NewSchedulerService(
	scheduler gocron.Scheduler,
	metricRepo *repository.MetricRepository,
	collectorRepo *repository.CollectorRepository,
) *SchedulerService {
	return &SchedulerService{
		scheduler:     scheduler,
		metricRepo:    metricRepo,
		collectorRepo: collectorRepo,
	}
}

// Start starts the scheduler. It should be called after all jobs are added to it.
func (s *SchedulerService) Start() {
	s.scheduler.Start()
}

// Shutdown shuts down the scheduler.
func (s *SchedulerService) Shutdown(ctx context.Context) error {
	return s.scheduler.ShutdownWithContext(ctx)
}

// Setup add jobs for all active collectors to the scheduler.
func (s *SchedulerService) Setup(ctx context.Context) error {
	activeCollectors, err := s.collectorRepo.ListActive(ctx)
	if err != nil {
		return err
	}

	for _, collector := range activeCollectors {
		err = s.AddJob(&collector)
		if err != nil {
			return err
		}
	}

	return nil
}

// AddJob schedules or reschedules a collector job.
func (s *SchedulerService) AddJob(config *model.CollectorRow) error {
	// Remove existing job with the same name if present
	for _, job := range s.scheduler.Jobs() {
		if job.Name() == config.Name {
			if err := s.scheduler.RemoveJob(job.ID()); err != nil {
				return fmt.Errorf("remove existing job %q: %w", config.Name, err)
			}
		}
	}

	_, err := s.scheduler.NewJob(
		gocron.CronJob(config.Cron, false),
		gocron.NewTask(s.collect, config),
		gocron.WithName(config.Name),
	)
	if err != nil {
		return fmt.Errorf("create job %q: %w", config.Name, err)
	}

	slog.Info("job scheduled", "name", config.Name, "cron", config.Cron)
	return nil
}

// collect is the gocron task handler for a single collector.
func (s *SchedulerService) collect(config *model.CollectorRow) {
	ctx := context.Background()

	data, errMsg, err := s.metricRepo.FetchMetrics(ctx, config.Address)
	if err != nil {
		slog.Error("collect error", "collector", config.Name, "error", err)
		return
	}

	var e *string
	if errMsg != nil {
		e = errMsg
		slog.Warn("collection returned error", "collector", config.Name, "error", *errMsg)
	} else {
		slog.Info("metrics fetched", "collector", config.Name, "metrics_count", len(data))
	}

	if err = s.metricRepo.SaveMetrics(ctx, config.ID, data, e); err != nil {
		slog.Error("save metrics error", "collector", config.Name, "error", err)
	}
}
