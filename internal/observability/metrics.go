package observability

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	Enqueued = prometheus.NewCounterVec(
		prometheus.CounterOpts{Name: "jobs_enqueued_total", Help: "Jobs enfileirados"},
		[]string{"queue"},
	)
	Processed = prometheus.NewCounterVec(
		prometheus.CounterOpts{Name: "jobs_processed_total", Help: "Jobs processados"},
		[]string{"queue"},
	)
	QueueLen = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{Name: "jobs_queue_length", Help: "Tamanho da fila"},
		[]string{"queue"},
	)
	ProcessSeconds = prometheus.NewConstHistogram(
		prometheus.HistogramOpts{Name: "job_processing_seconds", Help: "Tempo de processamento"},
	)
)

func MustRegisterAll() {
	prometheus.MustRegister(Enqueued, Processed, QueueLen, ProcessSeconds)
}
