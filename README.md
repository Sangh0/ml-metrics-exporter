# ML Metrics Exporter

ML 모델의 성능 메트릭을 수집하고 Prometheus 형식으로 노출하는 익스포터입니다.

## 📋 개요

ML 모델 서버가 동작 중일 때 다음 정보를 모니터링합니다:
- 응답 속도 (Latency)
- 요청 처리량 (Throughput)
- 에러 발생률
- 초당 요청 수 (RPS)

## ✨ 기능

- **메트릭 수집**: ML 모델의 성능 메트릭을 시뮬레이션하여 수집
- **Prometheus 형식 노출**: `/metrics` 엔드포인트를 통해 Prometheus가 스크래핑 가능한 형식으로 메트릭 제공
- **Swagger UI**: API 문서를 브라우저에서 확인 및 테스트 가능
- **Graceful Shutdown**: 안전한 서버 종료 지원

## 🛠 기술 스택

- **Go**: 1.25.5
- **Prometheus Client**: 메트릭 수집 및 노출
- **Swagger**: API 문서화

## 📦 설치 및 실행

### 사전 요구사항

- Go 1.25.5 이상

### 빌드
```bash
go build
```

### 실행

**기본 포트(8080)로 실행:**
```bash
./ml-metrics-exporter
```

**환경 변수로 포트 지정:**
```bash
PORT=9090 ./ml-metrics-exporter
```

**직접 실행 (빌드 없이):**
```bash
go run main.go
```

## 📁 프로젝트 구조

```
ml-metrics-exporter/
├── main.go                    # 서버 시작점
├── internal/
│   ├── config/               # 설정 관리
│   │   └── config.go
│   ├── metrics/              # Prometheus 메트릭 정의
│   │   └── metrics.go
│   ├── simulator/            # 메트릭 시뮬레이터
│   │   └── simulator.go
│   └── handlers/             # HTTP 핸들러
│       └── handlers.go
└── docs/                     # Swagger 문서
```

## 🌐 API 엔드포인트

### 메트릭 조회
```
GET /metrics
```
Prometheus 형식의 메트릭 데이터를 반환합니다.

**응답 예시:**
```
# HELP ml_model_inference_latency_seconds ML model inference latency in seconds
# TYPE ml_model_inference_latency_seconds histogram
ml_model_inference_latency_seconds_bucket{model_name="classifier",model_version="1.0.0",le="0.01"} 0
...
```

### 헬스체크
```
GET /health
```
서버의 상태를 확인합니다.

**응답 예시:**
```json
{
  "status": "healthy",
  "service": "ml-metrics-exporter"
}
```

### Swagger UI
```
GET /swagger/index.html
```
API 문서를 브라우저에서 확인할 수 있습니다.

## 📊 수집되는 메트릭

| 메트릭 이름 | 타입 | 설명 | 레이블 |
|------------|------|------|--------|
| `ml_model_inference_latency_seconds` | Histogram | 추론 지연시간 분포 | `model_name`, `model_version` |
| `ml_model_requests_total` | Counter | 총 요청 수 | `model_name`, `status` (success/error) |
| `ml_model_requests_per_second` | Gauge | 초당 요청 수 | `model_name` |
| `ml_model_errors_total` | Counter | 에러 발생 횟수 | `model_name`, `error_type` |
| `ml_model_info` | Gauge | 모델 정보 | `model_name`, `version`, `framework` |

## 🔧 환경변수

| 변수명 | 설명 | 기본값 |
|--------|------|--------|
| `PORT` | 서버 포트 | `8080` |

## 📝 사용 예시

### 서버 실행
```bash
go run main.go
```

서버가 시작되면 다음과 같은 메시지가 출력됩니다:
```
ML Metrics Exporter starting on port 8080
Metrics endpoint: http://localhost:8080/metrics
Health endpoint: http://localhost:8080/health
Swagger UI: http://localhost:8080/swagger/index.html
```

### 메트릭 확인
```bash
curl http://localhost:8080/metrics
```

### 헬스체크
```bash
curl http://localhost:8080/health
```

### Swagger UI 접속
브라우저에서 `http://localhost:8080/swagger/index.html` 접속
