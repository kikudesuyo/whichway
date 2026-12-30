package handler

import (
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func NewMux() http.Handler {
	// Cloud Run では .env を使わない (ローカル開発用)
	_ = godotenv.Load()
	if _, err := os.Stat("../../.env"); err == nil {
		_ = godotenv.Load("../../.env")
	} else if _, err := os.Stat(".env"); err == nil {
		_ = godotenv.Load(".env")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/routes", HandleRoutes)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	return mux
}
