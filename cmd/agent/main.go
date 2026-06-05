package main

import (
	"fmt"
	"github.com/voidrunr/go-metrix-server/internal/agent"
	"github.com/voidrunr/go-metrix-server/internal/config"
)

func main() {
	cfg := config.GetDefault()
	serverAddr := fmt.Sprintf("%s:%d", cfg.Addr, cfg.Port)
	a := agent.New(cfg.PollInterval, cfg.ReportInterval, serverAddr)
	a.Run()
}
