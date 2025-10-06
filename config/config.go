package config

import (
	"time"
)

type Config struct {
	API     APIConfig     `yaml:"api"`
	App     AppConfig     `yaml:"app"`
	Logging LoggingConfig `yaml:"logging"`
	Timeout TimeoutConfig `yaml:"timeout"`
}

type APIConfig struct {
	URL     string        `yaml:"url"`
	Token   string        `yaml:"token"`
	Timeout time.Duration `yaml:"timeout"`
	Retries int           `yaml:"retries"`
	Backoff time.Duration `yaml:"backoff"`
}

type AppConfig struct {
	Name        string `yaml:"name"`
	Version     string `yaml:"version"`
	Environment string `yaml:"environment"`
	OutputFile  string `yaml:"output_file"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

type TimeoutConfig struct {
	Request time.Duration `yaml:"request"`
	Total   time.Duration `yaml:"total"`
}

func Default() *Config {
	return &Config{
		API: APIConfig{
			URL:     "https://demo.beseller.com/graphql",
			Token:   "c2b05afc61b8d243e0c10b46a677cbf4eb98d09c",
			Timeout: 30 * time.Second,
			Retries: 3,
			Backoff: 1 * time.Second,
		},
		App: AppConfig{
			Name:        "yml-converter",
			Version:     "1.0.0",
			Environment: "production",
			OutputFile:  "catalog.yml",
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
		},
		Timeout: TimeoutConfig{
			Request: 10 * time.Second,
			Total:   60 * time.Second,
		},
	}
}
