package metrics

import (
	"regexp"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

var (
	VacanciesScraped = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "parser_vacancies_scraped_total",
		Help: "Total number of vacancies successfully scraped and saved",
	}, []string{"source"})

	WorkerErrors = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "parser_worker_errors_total",
		Help: "Total number of worker run errors",
	}, []string{"source"})

	WorkerDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "parser_worker_run_duration_seconds",
		Help:    "Duration of a single worker run in seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"source"})

	HttpRequestsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total HTTP requests split by method, path and status",
	}, []string{"method", "path", "status"})

	HttpRequestDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "HTTP request duration in seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path"})
)

func Init() {
	prometheus.Unregister(collectors.NewGoCollector())
	prometheus.Unregister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	prometheus.MustRegister(
		VacanciesScraped,
		WorkerErrors,
		WorkerDuration,
		HttpRequestsTotal,
		HttpRequestDuration,
	)
	prometheus.MustRegister(
		collectors.NewGoCollector(
			collectors.WithGoCollectorRuntimeMetrics(
				collectors.GoRuntimeMetricsRule{Matcher: regexp.MustCompile("/.*")},
			),
		),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
}
