package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/Sangh0/ml-metrics-exporter/internal/config"
)

// metric variables
var (
	// latency histogram - 추론 지연 시간 분포 측정
	LatencyHistogram = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "ml_model_inference_latency_seconds",
			Help:    "ML model inference latency in seconds",
			Buckets: []float64{0.01, 0.05, 0.1, 0.2, 0.5, 1.0}, // 10ms, 50ms, 100ms, 200ms, 500ms, 1000ms
		},
		[]string{"model_name", "model_version"},
	)

	// request counter - 총 요청 수 추적
	RequestCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ml_model_requests_total",
			Help: "Total number of ML model inference requests",
		},
		[]string{"model_name", "status"}, // status: success, error
	)

	// rps gauge - 초당 요청 수
	RpsGauge = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "ml_model_requests_per_second",
			Help: "Current requests per second for ML model",
		},
		[]string{"model_name"},
	)

	// error counter - 에러 발생 횟수
	ErrorCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ml_model_errors_total",
			Help: "Total number of errors in ML model inference",
		},
		[]string{"model_name", "error_type"},
	)

	// model info gauge - 모델 정보
	ModelInfo = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "ml_model_info",
			Help: "Information about ML model",
		},
		[]string{"model_name", "version", "framework"},
	)
)

// Init - 메트릭 초기화
func Init(cfg *config.Config) {
	prometheus.MustRegister(LatencyHistogram)
	prometheus.MustRegister(RequestCounter)
	prometheus.MustRegister(RpsGauge)
	prometheus.MustRegister(ErrorCounter)
	prometheus.MustRegister(ModelInfo)

	ModelInfo.WithLabelValues(
		cfg.Name,
		cfg.Version,
		cfg.Framework,
	).Set(1)
}
