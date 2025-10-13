package broker

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/Guilhermee-ds/BrokerGo/internal/models"
	"github.com/Guilhermee-ds/BrokerGo/internal/observability"
	"github.com/Guilhermee-ds/BrokerGo/internal/queue"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type Handler struct {
	Q *queue.RedisQueue
}

func NewHandler(q *queue.RedisQueue) *Handler { return &Handler{Q: q} }

func (h *Handler) Enqueue(w http.ResponseWriter, r *http.Request) {
	tr := otel.Tracer("broker")
	ctx, span := tr.Start(r.Context(), "enqueue")
	defer span.End()

	var job models.Job

	if err := json.NewDecoder(r.Body).Decode(&job); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if job.ID == "" {
		rand.Seed(time.Now().UnixNano())
		job.ID = fmt.Sprintf("job-%d", rand.Int())
	}

	queueName := r.URL.Query().Get("queue")
	if queueName == "" {
		// fallback por task/prioridade
		switch job.Task {
		case "pagamento", "critico":
			queueName = "jobs_high"
		case "email", "notificacao":
			queueName = "jobs_medium"
		default:
			queueName = "jobs_low"
		}
	}

	if err := h.Q.Enqueue(queueName, job); err != nil {
		http.Error(w, "enqueue failde", http.StatusInternalServerError)
		return
	}

	observability.Enqueued.WithLabelValues(queueName).Inc()
	if l, err := h.Q.LLen(queueName); err == nil {
		observability.QueueLen.WithLabelValues(queueName).Set(float64(l))
	}

	span.SetAttributes(
		attribute.String("queue", queueName),
		attribute.String("job.id", job.ID),
		attribute.String("job.task", job.Task),
	)
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(map[string]any{"status": "enqueued", "queue": queueName, "job": job})
}

func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	qs := []string{"jobs_high", "jobs_medium", "jobs_low"}
	out := map[string]int64{}
	for _, q := range qs {
		l, _ := h.Q.LLen(q)
		out[q] = l
	}
	_ = json.NewEncoder(w).Encode(out)
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.Q.Client.Ping(h.Q.Ctx).Err(); err != nil {
		http.Error(w, "redis down", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
