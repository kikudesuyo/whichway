package handler

import (
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func RunHTTPServer(w http.ResponseWriter, r *http.Request) {
	mux := NewMux()
	mux.ServeHTTP(w, r)
}

func NewMux() http.Handler {
	// Cloud Functions does not need .env normally,
	// but we keep it for local and fallback compatibility.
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
