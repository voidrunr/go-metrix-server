package main

import (
	"fmt"
	"github.com/voidrunr/go-metrix-server/internal/agent"
	"github.com/voidrunr/go-metrix-server/internal/config"
)

func main() {
	cfg := config.ParseAgentFlags()
	serverURL := fmt.Sprintf("http://%s", cfg.ServerAddr)
	a := agent.New(cfg.PollInterval, cfg.ReportInterval, serverURL)
	a.Run()
}
