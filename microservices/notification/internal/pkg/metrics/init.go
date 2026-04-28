package metrics

import (
	"regexp"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

var (
	MessagesProcessed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "kafka_messages_processed_total",
			Help: "Количество обработанных сообщений",
		},
		[]string{"topic", "partition"})

	ConsumerLag = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "kafka_consumer_lag",
			Help: "Текущая задержка консьюмера (lag)",
		},
		[]string{"topic", "partition", "group"})

	NotificationsSent = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "notifications_sent_total",
			Help: "Количество успешно отправленных уведомлений",
		},
		[]string{"type"}) // type: "email" | "sms"

	NotificationsFailed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "notifications_failed_total",
			Help: "Количество уведомлений с ошибкой отправки",
		},
		[]string{"type"})
)

func Init() {
	prometheus.MustRegister(MessagesProcessed)
	prometheus.MustRegister(ConsumerLag)
	prometheus.MustRegister(NotificationsSent)
	prometheus.MustRegister(NotificationsFailed)

	prometheus.Unregister(collectors.NewGoCollector())
	prometheus.Unregister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	prometheus.MustRegister(
		collectors.NewGoCollector(
			collectors.WithGoCollectorRuntimeMetrics(
				collectors.GoRuntimeMetricsRule{Matcher: regexp.MustCompile("/.*")},
			),
		),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
}
