package mocks

import (
	"context"
	"fmt"
	"test/api"
	"test/logger"
	"test/metrics"
	"test/models"
	"test/services"
	"test/yml"
)

type MockAPIClient struct{}

func NewMockAPIClient() api.APIClient {
	return &MockAPIClient{}
}

func (m *MockAPIClient) FetchCategories(ctx context.Context) ([]models.Category, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	return []models.Category{
		{ID: 1, Name: "Тестовая категория 1"},
		{ID: 2, Name: "Тестовая категория 2"},
	}, nil
}

func (m *MockAPIClient) FetchProducts(ctx context.Context) ([]models.Product, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	return []models.Product{
		{
			ID:       1,
			Name:     "Тестовый товар 1",
			Price:    100.0,
			StatusID: 1,
			Category: struct {
				ID int `json:"id"`
			}{ID: 1},
		},
		{
			ID:       2,
			Name:     "Тестовый товар 2",
			Price:    200.0,
			StatusID: 2,
			Category: struct {
				ID int `json:"id"`
			}{ID: 2},
		},
	}, nil
}

type MockYMLGenerator struct{}

func NewMockYMLGenerator() yml.YMLGenerator {
	return &MockYMLGenerator{}
}

func (m *MockYMLGenerator) CreateFile(ctx context.Context, categories []models.Category, products []models.Product) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	fmt.Printf("Мок: Создан файл с %d категориями и %d товарами\n", len(categories), len(products))
	return nil
}

func NewMockServices() (api.APIClient, services.FilterService, yml.YMLGenerator) {
	log := logger.New("info", "text")
	m := metrics.New()

	client := NewMockAPIClient()
	filterService := services.NewFilterService(1, log, m)
	ymlGenerator := NewMockYMLGenerator()

	return client, filterService, ymlGenerator
}
