package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"test/api"
	"test/config"
	"test/logger"
	"test/metrics"
	"test/services"
	"test/validator"
	"test/yml"
)

func main() {
	cfg := config.Default()
	log := logger.New(cfg.Logging.Level, cfg.Logging.Format)
	m := metrics.New()
	validator := validator.New()

	log.Info("Starting application",
		"name", cfg.App.Name,
		"version", cfg.App.Version,
		"environment", cfg.App.Environment)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout.Total)
	defer cancel()

	if err := run(ctx, cfg, log, m, validator); err != nil {
		log.Error("Application failed", "error", err)
		os.Exit(1)
	}

	log.Info("Application completed successfully")
}

func run(ctx context.Context, cfg *config.Config, log logger.Logger, m metrics.Metrics, validator validator.Validator) error {
	if err := validator.ValidateConfig(cfg.API.URL, cfg.API.Token); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	client := api.NewClient(&cfg.API, log, m)
	filterService := services.NewFilterService(1, log, m)
	ymlGenerator := yml.NewGenerator(&cfg.App, log, m)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		select {
		case sig := <-sigChan:
			log.Info("Received signal, shutting down gracefully", "signal", sig)
			cancel()
		case <-ctx.Done():
		}
	}()

	return processData(ctx, client, filterService, ymlGenerator, log, m)
}

func processData(
	ctx context.Context,
	client api.APIClient,
	filterService services.FilterService,
	ymlGenerator yml.YMLGenerator,
	log logger.Logger,
	m metrics.Metrics,
) error {
	log.Info("Fetching categories...")
	categories, err := client.FetchCategories(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch categories: %w", err)
	}
	m.SetCategoriesCount(len(categories))

	log.Info("Fetching products...")
	products, err := client.FetchProducts(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch products: %w", err)
	}

	log.Info("Filtering new products...")
	newProducts, err := filterService.FilterNewProducts(products)
	if err != nil {
		return fmt.Errorf("failed to filter products: %w", err)
	}

	log.Info("Creating YML file...")
	if err := ymlGenerator.CreateFile(ctx, categories, newProducts); err != nil {
		return fmt.Errorf("failed to create YML file: %w", err)
	}

	stats := m.GetStats()
	log.Info("Processing completed successfully",
		"categories", stats["categories_count"],
		"products", stats["products_count"],
		"new_products", stats["new_products_count"],
		"requests_total", stats["requests_total"],
		"requests_success", stats["requests_success"],
		"requests_failed", stats["requests_failed"])

	return nil
}
