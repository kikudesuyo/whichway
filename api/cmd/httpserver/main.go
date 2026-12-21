package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/kikudesuyo/whichway/api/app/handler"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	server := &http.Server{Addr: ":" + port, Handler: handler.NewMux(), ReadHeaderTimeout: 10 * time.Second}
	log.Printf("サーバーを起動します: http://localhost:%s", port)
	log.Fatal(server.ListenAndServe())
}
