package parser_workers

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"parser/internal/app/adapters/secondary/scraper"
	"parser/internal/app/application/ports"
	"parser/internal/pkg/metrics"

	"go.uber.org/fx"
)

type SiteConfig struct {
	Name     string        `koanf:"name"`
	URL      string        `koanf:"url"`
	Interval time.Duration `koanf:"interval"`
}

type SchedulerConfig struct {
	Sites []SiteConfig `koanf:"sites"`
}

type Worker struct {
	name     string
	interval time.Duration
	lastRun  time.Time
	scraper  ports.Scraper
	parser   ports.Parser
	repo     ports.VacancyRepository
	logger   *slog.Logger
}

type Scheduler struct {
	workers []*Worker
	logger  *slog.Logger
}

func NewWorkers(
	cfg SchedulerConfig,
	p ports.Parser,
	repo ports.VacancyRepository,
	logger *slog.Logger,
) []*Worker {
	workers := make([]*Worker, 0, len(cfg.Sites))
	for _, site := range cfg.Sites {
		workers = append(workers, &Worker{
			name:     site.Name,
			interval: site.Interval,
			scraper:  scraper.New(site.Name, site.URL),
			parser:   p,
			repo:     repo,
			logger:   logger,
		})
	}
	return workers
}

func (w *Worker) run(ctx context.Context) (int, error) {
	data, err := w.scraper.Fetch(ctx, w.lastRun)
	if err != nil {
		return 0, fmt.Errorf("fetch: %w", err)
	}

	vacancies, err := w.parser.Parse(ctx, w.name, data)
	if err != nil {
		return 0, fmt.Errorf("parse: %w", err)
	}

	if len(vacancies) == 0 {
		w.lastRun = time.Now()
		return 0, nil
	}

	if err := w.repo.Upsert(ctx, vacancies); err != nil {
		return 0, fmt.Errorf("upsert: %w", err)
	}

	w.lastRun = time.Now()
	return len(vacancies), nil
}

func NewScheduler(workers []*Worker, logger *slog.Logger) *Scheduler {
	return &Scheduler{workers: workers, logger: logger}
}

func (s *Scheduler) start(ctx context.Context) {
	for _, w := range s.workers {
		go s.runWorker(ctx, w)
	}
}

func (s *Scheduler) runWorker(ctx context.Context, w *Worker) {
	interval := w.interval
	if interval <= 0 {
		interval = 15 * time.Minute
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	
	s.execute(ctx, w)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.execute(ctx, w)
		}
	}
}

func (s *Scheduler) execute(ctx context.Context, w *Worker) {
	start := time.Now()
	count, err := w.run(ctx)
	duration := time.Since(start)

	metrics.WorkerDuration.WithLabelValues(w.name).Observe(duration.Seconds())

	if err != nil {
		s.logger.Error("worker run failed", "source", w.name, "error", err)
		metrics.WorkerErrors.WithLabelValues(w.name).Inc()
		return
	}

	if count > 0 {
		metrics.VacanciesScraped.WithLabelValues(w.name).Add(float64(count))
	}
	s.logger.Info("worker run completed", "source", w.name, "vacancies", count, "duration", duration)
}

func Run(lc fx.Lifecycle, s *Scheduler) {
	ctx, cancel := context.WithCancel(context.Background())
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			s.start(ctx)
			return nil
		},
		OnStop: func(_ context.Context) error {
			cancel()
			return nil
		},
	})
}
