package handlers

import (
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	httpSwagger "github.com/swaggo/http-swagger"
)

// healthHandler 헬스체크 엔드포인트
// @Summary 헬스체크
// @Description 서버의 상태를 확인합니다
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string "서버 상태 정보"
// @Router /health [get]
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"healthy","service":"ml-metrics-exporter"}`)
}

// metricsHandler 메트릭 엔드포인트 (Prometheus 형식)
// @Summary Prometheus 메트릭 조회
// @Description Prometheus 형식의 ML 모델 메트릭을 반환합니다
// @Tags metrics
// @Accept json
// @Produce plain
// @Success 200 {string} string "Prometheus 형식의 메트릭 데이터"
// @Router /metrics [get]
func metricsHandler(w http.ResponseWriter, r *http.Request) {
	promhttp.Handler().ServeHTTP(w, r)
}

// SetupRoutes 라우터 설정
func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/metrics", metricsHandler)
	mux.HandleFunc("/swagger/", httpSwagger.WrapHandler)
	return mux
}
