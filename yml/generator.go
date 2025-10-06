package yml

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"test/config"
	"test/errors"
	"test/logger"
	"test/metrics"
	"test/models"
	"test/validator"
	"time"
)

type YMLGenerator interface {
	CreateFile(ctx context.Context, categories []models.Category, products []models.Product) error
}

type generator struct {
	config    *config.AppConfig
	logger    logger.Logger
	metrics   metrics.Metrics
	validator validator.Validator
}

func NewGenerator(cfg *config.AppConfig, log logger.Logger, m metrics.Metrics) YMLGenerator {
	return &generator{
		config:    cfg,
		logger:    log,
		metrics:   m,
		validator: validator.New(),
	}
}

func (g *generator) CreateFile(ctx context.Context, categories []models.Category, products []models.Product) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if err := g.validator.ValidateCategories(categories); err != nil {
		g.logger.Error("Invalid categories data", "error", err)
		return err
	}

	if err := g.validator.ValidateProducts(products); err != nil {
		g.logger.Error("Invalid products data", "error", err)
		return err
	}

	ymlCatalog := models.YMLCatalog{
		Date: time.Now().Format("2006-01-02 15:04"),
		Shop: models.YMLShop{
			Name:    g.config.Name,
			Company: "Beseller Demo Store",
			URL:     "https://demo.beseller.com",
		},
		Offers: models.YMLOffers{},
	}

	for _, cat := range categories {
		ymlCatalog.Shop.Categories = append(ymlCatalog.Shop.Categories, models.YMLCategory{
			ID:   cat.ID,
			Name: cat.Name,
		})
	}

	for _, product := range products {
		ymlOffer := models.YMLOffer{
			ID:          product.ID,
			Name:        product.Name,
			Description: "Товар",
			Price:       product.Price,
			CategoryID:  product.Category.ID,
			Available:   true,
		}

		ymlCatalog.Offers.Offer = append(ymlCatalog.Offers.Offer, ymlOffer)
	}

	file, err := os.Create(g.config.OutputFile)
	if err != nil {
		return errors.NewFileCreateError(err, g.config.OutputFile)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			g.logger.Error("Failed to close file", "error", closeErr)
		}
	}()

	if err := g.writeYMLContent(file, ymlCatalog); err != nil {
		return errors.NewFileWriteError(err, g.config.OutputFile)
	}

	g.logger.Info("Successfully created YML file",
		"file", g.config.OutputFile,
		"categories", len(categories),
		"products", len(products))

	return nil
}

func (g *generator) writeYMLContent(file *os.File, catalog models.YMLCatalog) error {
	if _, err := fmt.Fprintf(file, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(file, "<!DOCTYPE yml_catalog SYSTEM \"shops.dtd\">\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(file, "<yml_catalog date=\"%s\">\n", catalog.Date); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(file, "  <shop>\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(file, "    <name>%s</name>\n", catalog.Shop.Name); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(file, "    <company>%s</company>\n", catalog.Shop.Company); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(file, "    <url>%s</url>\n", catalog.Shop.URL); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(file, "    <categories>\n"); err != nil {
		return err
	}
	for _, cat := range catalog.Shop.Categories {
		if _, err := fmt.Fprintf(file, "      <category id=\"%d\">%s</category>\n", cat.ID, cat.Name); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(file, "    </categories>\n"); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(file, "    <offers>\n"); err != nil {
		return err
	}
	for _, offer := range catalog.Offers.Offer {
		if _, err := fmt.Fprintf(file, "      <offer id=\"%d\" available=\"%s\">\n",
			offer.ID, strconv.FormatBool(offer.Available)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(file, "        <name>%s</name>\n", offer.Name); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(file, "        <description>%s</description>\n", offer.Description); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(file, "        <price>%.2f</price>\n", offer.Price); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(file, "        <categoryId>%d</categoryId>\n", offer.CategoryID); err != nil {
			return err
		}
		if offer.Picture != "" {
			if _, err := fmt.Fprintf(file, "        <picture>%s</picture>\n", offer.Picture); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(file, "      </offer>\n"); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(file, "    </offers>\n"); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(file, "  </shop>\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(file, "</yml_catalog>\n"); err != nil {
		return err
	}

	return nil
}
