package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	OutcomeOK    = "ok"
	OutcomeError = "error"

	// KindPrompt and KindCompletion label anthropic_tokens_total.
	KindPrompt     = "prompt"
	KindCompletion = "completion"
)

// Collectors are process-wide on the default registry, following the same
// "initialise once, call via package functions" rule as the logger.
var (
	requestsTotal    = promauto.NewCounter(prometheus.CounterOpts{Name: "todobot_requests_total"})
	requestsRejected = promauto.NewCounter(prometheus.CounterOpts{Name: "todobot_requests_rejected_total"})
	jobsTotal        = promauto.NewCounter(prometheus.CounterOpts{Name: "todobot_jobs_total"})
	jobsFailed       = promauto.NewCounter(prometheus.CounterOpts{Name: "todobot_jobs_failed_total"})
	listsCreated     = promauto.NewCounter(prometheus.CounterOpts{Name: "todobot_lists_created_total"})
	listsUpdated     = promauto.NewCounter(prometheus.CounterOpts{Name: "todobot_lists_updated_total"})
	transcriptions   = promauto.NewCounter(prometheus.CounterOpts{Name: "todobot_transcriptions_total"})
	queueDepth       = promauto.NewGauge(prometheus.GaugeOpts{Name: "todobot_queue_depth"})
	errorsTotal      = promauto.NewCounter(prometheus.CounterOpts{Name: "todobot_errors_total"})

	updatesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "bot_updates_total",
	}, []string{"handler", "outcome"})
	updateDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "bot_update_duration_seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"handler"})

	openaiRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "openai_requests_total",
	}, []string{"operation", "outcome"})
	openaiDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "openai_request_duration_seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"operation"})

	anthropicRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "anthropic_requests_total",
	}, []string{"operation", "outcome"})
	anthropicDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "anthropic_request_duration_seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"operation"})
	anthropicTokens = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "anthropic_tokens_total",
	}, []string{"operation", "kind"})
)

// IncRequest records a request accepted from a user.
func IncRequest() { requestsTotal.Inc() }

// IncRejected records a request turned away by rate limiting or a full queue.
func IncRejected() { requestsRejected.Inc() }

// IncJob records a job that finished and was delivered.
func IncJob() { jobsTotal.Inc() }

// IncJobFailed records a job that ended without a delivery.
func IncJobFailed() { jobsFailed.Inc() }

// IncListCreated records a list built from scratch.
func IncListCreated() { listsCreated.Inc() }

// IncListUpdated records a list changed by a reply.
func IncListUpdated() { listsUpdated.Inc() }

// IncTranscription records a voice message sent for transcription.
func IncTranscription() { transcriptions.Inc() }

// SetQueueDepth publishes how many jobs are waiting for a worker.
func SetQueueDepth(n int) { queueDepth.Set(float64(n)) }

// IncErrors records an error-level event. Called by the logging hook, not
// directly.
func IncErrors() { errorsTotal.Inc() }

// ObserveUpdate records one handled Telegram update.
func ObserveUpdate(handler string, start time.Time, err error) {
	updatesTotal.WithLabelValues(handler, outcome(err)).Inc()
	updateDuration.WithLabelValues(handler).Observe(time.Since(start).Seconds())
}

// ObserveOpenAI records one OpenAI call.
func ObserveOpenAI(operation string, start time.Time, err error) {
	openaiRequests.WithLabelValues(operation, outcome(err)).Inc()
	openaiDuration.WithLabelValues(operation).Observe(time.Since(start).Seconds())
}

// ObserveAnthropic records one Claude call.
func ObserveAnthropic(operation string, start time.Time, err error) {
	anthropicRequests.WithLabelValues(operation, outcome(err)).Inc()
	anthropicDuration.WithLabelValues(operation).Observe(time.Since(start).Seconds())
}

// AddAnthropicTokens records the usage reported by a Claude response.
func AddAnthropicTokens(operation string, prompt, completion int64) {
	anthropicTokens.WithLabelValues(operation, KindPrompt).Add(float64(prompt))
	anthropicTokens.WithLabelValues(operation, KindCompletion).Add(float64(completion))
}

// Handler renders every registered collector in Prometheus text format.
func Handler() http.Handler { return promhttp.Handler() }

func outcome(err error) string {
	if err != nil {
		return OutcomeError
	}

	return OutcomeOK
}
