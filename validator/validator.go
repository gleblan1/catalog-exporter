package validator

import (
	"fmt"
	"net/url"
	"test/errors"
	"test/models"
)

type Validator interface {
	ValidateConfig(apiURL, token string) error
	ValidateCategory(category models.Category) error
	ValidateProduct(product models.Product) error
	ValidateCategories(categories []models.Category) error
	ValidateProducts(products []models.Product) error
}

type validator struct{}

func New() Validator {
	return &validator{}
}

func (v *validator) ValidateConfig(apiURL, token string) error {
	if apiURL == "" {
		return errors.NewValidationError("apiURL", apiURL)
	}

	if _, err := url.Parse(apiURL); err != nil {
		return errors.NewValidationError("apiURL", fmt.Sprintf("invalid URL: %v", err))
	}

	if token == "" {
		return errors.NewValidationError("token", token)
	}

	return nil
}

func (v *validator) ValidateCategory(category models.Category) error {
	if category.ID <= 0 {
		return errors.NewValidationError("category.id", category.ID)
	}

	if category.Name == "" {
		return errors.NewValidationError("category.name", category.Name)
	}

	return nil
}

func (v *validator) ValidateProduct(product models.Product) error {
	if product.ID <= 0 {
		return errors.NewValidationError("product.id", product.ID)
	}

	if product.Name == "" {
		return errors.NewValidationError("product.name", product.Name)
	}

	if product.Price < 0 {
		return errors.NewValidationError("product.price", product.Price)
	}

	if product.StatusID <= 0 {
		return errors.NewValidationError("product.statusId", product.StatusID)
	}

	if product.Category.ID <= 0 {
		return errors.NewValidationError("product.category.id", product.Category.ID)
	}

	return nil
}

func (v *validator) ValidateCategories(categories []models.Category) error {
	if len(categories) == 0 {
		return errors.NewValidationError("categories", "empty slice")
	}

	for i, category := range categories {
		if err := v.ValidateCategory(category); err != nil {
			return fmt.Errorf("category[%d]: %w", i, err)
		}
	}

	return nil
}

func (v *validator) ValidateProducts(products []models.Product) error {
	if len(products) == 0 {
		return errors.NewValidationError("products", "empty slice")
	}

	for i, product := range products {
		if err := v.ValidateProduct(product); err != nil {
			return fmt.Errorf("product[%d]: %w", i, err)
		}
	}

	return nil
}
