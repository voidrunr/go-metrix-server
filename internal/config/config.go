package config

import (
	"flag"
	"time"
)

type Config struct {
	ServerAddr     string
	PollInterval   time.Duration
	ReportInterval time.Duration
}

func ParseServerFlags() Config {
	var cfg Config
	flag.StringVar(&cfg.ServerAddr, "a", "localhost:8080", "address of HTTP server")
	flag.Parse()
	return cfg
}

func ParseAgentFlags() Config {
	var cfg Config
	flag.StringVar(&cfg.ServerAddr, "a", "localhost:8080", "address of HTTP server")
	ri := flag.Int("r", 10, "report interval in seconds")
	pi := flag.Int("p", 2, "poll interval in seconds")
	flag.Parse()
	cfg.ReportInterval = time.Duration(*ri) * time.Second
	cfg.PollInterval = time.Duration(*pi) * time.Second
	return cfg
}
