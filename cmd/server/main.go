package main

import (
	"log"
	"net/http"

	"alerting_service/internal/alert"
	httpapi "alerting_service/internal/http"
)

func main() {
	svc := alert.NewService()

	// Start HTTP server
	h := httpapi.NewHandler(svc)
	srv := &http.Server{
		Addr:    ":8881",
		Handler: h.Routes(),
	}

	go func() {
		log.Println("HTTP server listening on :8881")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	// Attempt to start gRPC server (no-op unless built with gRPC tag)
	go startGRPCServer(":50051", svc)

	// shutdown sequence
	select {}
}
