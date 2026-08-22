package main

import (
	"log"
	"net/http"

	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/config"
	"example.com/microscopy-review-service/internal/httpapi"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/service"
	"example.com/microscopy-review-service/internal/store"
)

func main() {
	cfg := config.FromFlags()
	repository := store.NewMemoryRepository()
	events := audit.NewEventLog()
	stats := metrics.NewRegistry()
	application := service.NewApplication(repository, events, stats)
	handler := httpapi.NewRouter(application, stats)
	log.Printf("microscopy review service listening on %s", cfg.Address)
	if err := http.ListenAndServe(cfg.Address, handler); err != nil {
		log.Fatal(err)
	}
}
