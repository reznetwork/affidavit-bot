package main

import (
	"log"
	"os"

	"github.com/affidavit/orchestrator/internal/orchestrator"
)

func main() {
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	apiURL := getEnv("API_URL", "http://localhost:8080")

	orch, err := orchestrator.New(redisAddr, apiURL)
	if err != nil {
		log.Fatalf("orchestrator: %v", err)
	}

	log.Println("Mbot Orchestrator starting...")
	if err := orch.Run(); err != nil {
		log.Fatalf("run: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
