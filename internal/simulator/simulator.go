package simulator

import (
	"context"
	"math/rand"
	"time"

	"github.com/Sangh0/ml-metrics-exporter/internal/config"
	"github.com/Sangh0/ml-metrics-exporter/internal/metrics"
)

// Start는 메트릭 시뮬레이터를 시작하는 함수
func Start(ctx context.Context, cfg *config.Config) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	rand.Seed(time.Now().UnixNano())

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Latency 시뮬레이션: 정규분포 기반 (평균 50ms, 표준편차 10ms)
			// Box-Muller 변환을 사용한 정규분포 근사
			latency := 0.05 + (rand.NormFloat64() * 0.01) // 평균 50ms, 표준편차 10ms
			if latency < 0 {
				latency = 0.01 // 최소값 10ms
			}
			metrics.LatencyHistogram.WithLabelValues(
				cfg.Name,
				cfg.Version,	
			).Observe(latency)

			// Request Count 증가 (1초에 5-15개 요청 시뮬레이션)
			requestCount := rand.Intn(11) + 5 // 5-15
			for i := 0; i < requestCount; i++ {
				// 에러율 1-2% 시뮬레이션
				if rand.Float64() < 0.015 { // 1.5% 에러율
					metrics.RequestCounter.WithLabelValues(
						cfg.Name,
						"error",
					).Inc()
					metrics.ErrorCounter.WithLabelValues(
						cfg.Name,
						"inference_error",
					).Inc()
				} else {
					metrics.RequestCounter.WithLabelValues(
						cfg.Name,
						"success",
					).Inc()
				}
			}

			// RPS 업데이트
			metrics.RpsGauge.WithLabelValues(cfg.Name).Set(float64(requestCount))
		}
	}
}
