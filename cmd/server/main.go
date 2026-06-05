package main

import (
	"fmt"
	"log"
	"net/http"
	"github.com/voidrunr/go-metrix-server/internal/config"
	"github.com/voidrunr/go-metrix-server/internal/handler"
	"github.com/voidrunr/go-metrix-server/internal/repository"
)

func main() {
	cfg := config.GetDefault()
	stg := repository.NewMemStorage()
	hlr := handler.NewMetricsHandler(stg)

	log.Printf("Serving on %s port %d", cfg.Addr, cfg.Port)

	err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.Port), hlr);
	if  err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
