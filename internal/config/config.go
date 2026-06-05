package config

import "time"

type Config struct {
	Addr           string
	Port           int
	PollInterval   time.Duration
	ReportInterval time.Duration
}

func GetDefault() Config {
	return Config{
		Addr:           "http://localhost",
		Port:           8080,
		PollInterval:   2 * time.Second,
		ReportInterval: 10 * time.Second,
	}
}
