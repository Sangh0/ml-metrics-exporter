// @title ML Metrics Exporter API
// @version 1.0
// @description ML 모델 메트릭을 수집하고 Prometheus 형식으로 노출하는 익스포터 API
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/Sangh0/ml-metrics-exporter/docs" 
	"github.com/Sangh0/ml-metrics-exporter/internal/config"
	"github.com/Sangh0/ml-metrics-exporter/internal/handlers"
	"github.com/Sangh0/ml-metrics-exporter/internal/metrics"
	"github.com/Sangh0/ml-metrics-exporter/internal/simulator"
)

func main() {
	// port 설정
	cfg := config.GetConfig()
	port := cfg.Port

	// 메트릭 초기화
	metrics.Init(cfg)

	// 라우터 설정
	mux := handlers.SetupRoutes()
	
	// HTTP 서버 생성
	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	// 컨텍스트 생성 (graceful shutdown용)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 메트릭 시뮬레이터 시작
	go simulator.Start(ctx, cfg)

	// 서버 시작 (고루틴)
	go func() {
		fmt.Printf("ML Metrics Exporter starting on port %s\n", port)
		fmt.Printf("Metrics endpoint: http://localhost:%s/metrics\n", port)
		fmt.Printf("Health endpoint: http://localhost:%s/health\n", port)
		fmt.Printf("Swagger UI: http://localhost:%s/swagger/index.html\n", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown 처리
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\nShutting down server...")
	cancel() // 시뮬레이터 중지

	// 서버 종료 (5초 타임아웃)
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		fmt.Fprintf(os.Stderr, "Server shutdown error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Server stopped gracefully")
}
