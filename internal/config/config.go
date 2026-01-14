package config

import "os"

// Config는 Application 설정을 담는 구조체
type Config struct {
	Name string
	Version string
	Framework string
	Port string
}

func GetConfig() *Config {
	// Config 구조체를 생성하고 초기값 설정
	cfg := &Config{
		Name: "classifier",
		Version: "1.0.0",
		Framework: "pytorch",
		Port: "8080",
	}

	// 환경변수에서 값을 가져와서 설정
	if port := os.Getenv("PORT"); port != "" {
		cfg.Port = port
	}

	return cfg
}