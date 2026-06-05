package main

import (
	"log"
	"net/http"

	"github.com/voidrunr/go-metrix-server/internal/config"
	"github.com/voidrunr/go-metrix-server/internal/handler"
	"github.com/voidrunr/go-metrix-server/internal/repository"
)

func main() {
	cfg := config.ParseServerFlags()
	stg := repository.NewMemStorage()
	hlr := handler.NewMetricsHandler(stg)

	log.Printf("Serving on %s", cfg.ServerAddr)

	err := http.ListenAndServe(cfg.ServerAddr, hlr)
	if err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
