package services

import (
	"test/logger"
	"test/metrics"
	"test/models"
	"test/validator"
)

type FilterService interface {
	FilterNewProducts(products []models.Product) ([]models.Product, error)
}

type filterService struct {
	newStatus int
	logger    logger.Logger
	metrics   metrics.Metrics
	validator validator.Validator
}

func NewFilterService(newStatus int, log logger.Logger, m metrics.Metrics) FilterService {
	return &filterService{
		newStatus: newStatus,
		logger:    log,
		metrics:   m,
		validator: validator.New(),
	}
}

func (f *filterService) FilterNewProducts(products []models.Product) ([]models.Product, error) {
	if err := f.validator.ValidateProducts(products); err != nil {
		f.logger.Error("Invalid products data", "error", err)
		return nil, err
	}

	var newProducts []models.Product
	for _, product := range products {
		if product.StatusID == f.newStatus {
			newProducts = append(newProducts, product)
		}
	}

	f.logger.Info("Filtered products",
		"total", len(products),
		"new", len(newProducts),
		"status", f.newStatus)

	f.metrics.SetProductsCount(len(products))
	f.metrics.SetNewProductsCount(len(newProducts))

	return newProducts, nil
}
