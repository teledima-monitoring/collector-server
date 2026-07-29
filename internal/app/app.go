package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/teledima-monitoring/collector-server/internal/handler"
	"github.com/teledima-monitoring/collector-server/internal/repository"
	"github.com/teledima-monitoring/collector-server/internal/service"

	"github.com/go-co-op/gocron/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// App holds dependencies for the application.
type App struct {
	echo             *echo.Echo
	dbPool           *pgxpool.Pool
	schedulerService *service.SchedulerService
}

// New creates and wires up the application.
func New(dbURL string) (*App, error) {
	// Database pool — shared across the entire app.
	dbPool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		return nil, fmt.Errorf("creating database pool: %w", err)
	}

	// scheduler
	scheduler, err := gocron.NewScheduler(gocron.WithLimitConcurrentJobs(10, gocron.LimitModeWait))
	if err != nil {
		return nil, fmt.Errorf("create scheduler: %w", err)
	}

	httpClient := http.Client{
		Timeout: 60 * time.Second,
	}

	// Repositories.
	metricsRepo := repository.NewMetricRepository(dbPool, &httpClient)
	collectorRepo := repository.NewCollectorRepository(dbPool)

	// Services.
	schedulerService := service.NewSchedulerService(scheduler, metricsRepo, collectorRepo)

	// Handlers.
	collectorHandler := handler.NewCollectorHandler(collectorRepo, schedulerService)
	metricsHandler := handler.NewMetricsHandler(metricsRepo, collectorRepo)

	return &App{
		echo:             echoServer(collectorHandler, metricsHandler),
		dbPool:           dbPool,
		schedulerService: schedulerService,
	}, nil
}

func echoServer(collectorHandler *handler.CollectorHandler, metricsHandler *handler.MetricHandler) *echo.Echo {
	// Echo server.
	e := echo.New()
	e.Use(middleware.RequestLogger())

	e.GET("/ping", func(c *echo.Context) error {
		return c.String(http.StatusOK, "pong")
	})

	e.GET("/collectos", collectorHandler.GetCollectors)
	e.POST("/collectors", collectorHandler.InitCollector)
	e.POST("/metrics", metricsHandler.GetMetrics)

	return e
}

func (a *App) startScheduler(ctx context.Context) error {
	err := a.schedulerService.Setup(ctx)
	if err != nil {
		return fmt.Errorf("setup scheduler: %w", err)
	}

	a.schedulerService.Start()

	return nil
}

// Start begins serving HTTP and running the scheduler.
func (a *App) Start(ctx context.Context) error {
	slog.Info("starting scheduler")
	err := a.startScheduler(ctx)
	if err != nil {
		return err
	}

	sc := echo.StartConfig{
		Address: ":1323",
	}

	return sc.Start(ctx, a.echo)
}

// Shutdown stops the scheduler and closes the database pool.
func (a *App) Shutdown(ctx context.Context) error {
	slog.Info("shutting down scheduler")

	err := a.schedulerService.Shutdown(ctx)
	if err != nil {
		return fmt.Errorf("shutting down scheduler: %w", err)
	}

	slog.Info("closing database pool")
	a.dbPool.Close()

	slog.Info("shutdown complete")

	return nil
}
