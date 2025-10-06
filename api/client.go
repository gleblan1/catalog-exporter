package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"test/config"
	"test/errors"
	"test/logger"
	"test/metrics"
	"test/models"
	"time"
)

type APIClient interface {
	FetchCategories(ctx context.Context) ([]models.Category, error)
	FetchProducts(ctx context.Context) ([]models.Product, error)
}

type Client struct {
	httpClient *http.Client
	config     *config.APIConfig
	logger     logger.Logger
	metrics    metrics.Metrics
}

func NewClient(cfg *config.APIConfig, log logger.Logger, m metrics.Metrics) APIClient {
	return &Client{
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
		config:  cfg,
		logger:  log,
		metrics: m,
	}
}

func (c *Client) FetchCategories(ctx context.Context) ([]models.Category, error) {
	query := `
		query FilterCategory {
			filterCategory {
				id
				name
			}
		}
	`

	var response models.GraphQLResponse
	err := c.makeRequestWithRetry(ctx, query, &response)
	if err != nil {
		return nil, err
	}

	if len(response.Errors) > 0 {
		c.logger.Error("GraphQL errors in categories request", "errors", response.Errors)
		return nil, errors.NewAPIParseError(nil, fmt.Sprintf("GraphQL errors: %v", response.Errors))
	}

	c.logger.Info("Successfully fetched categories", "count", len(response.Data.FilterCategory))
	return response.Data.FilterCategory, nil
}

func (c *Client) FetchProducts(ctx context.Context) ([]models.Product, error) {
	query := `
		query FilterProduct {
			filterProduct {
				id
				name
				price
				statusId
				category {
					id
				}
			}
		}
	`

	var response models.GraphQLResponse
	err := c.makeRequestWithRetry(ctx, query, &response)
	if err != nil {
		return nil, err
	}

	if len(response.Errors) > 0 {
		c.logger.Error("GraphQL errors in products request", "errors", response.Errors)
		return nil, errors.NewAPIParseError(nil, fmt.Sprintf("GraphQL errors: %v", response.Errors))
	}

	c.logger.Info("Successfully fetched products", "count", len(response.Data.FilterProduct))
	return response.Data.FilterProduct, nil
}

func (c *Client) makeRequestWithRetry(ctx context.Context, query string, response interface{}) error {
	var lastErr error

	for attempt := 0; attempt <= c.config.Retries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(attempt) * c.config.Backoff
			c.logger.Debug("Retrying request", "attempt", attempt, "backoff", backoff)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		err := c.makeRequest(ctx, query, response)
		if err == nil {
			c.metrics.IncRequestsSuccess()
			return nil
		}

		lastErr = err
		c.metrics.IncRequestsFailed()

		if !errors.IsRetryableError(err) {
			c.logger.Error("Non-retryable error", "error", err)
			break
		}

		c.logger.Warn("Request failed, will retry", "attempt", attempt, "error", err)
	}

	c.logger.Error("All retry attempts failed", "retries", c.config.Retries, "error", lastErr)
	return errors.NewAPIRequestError(lastErr, c.config.URL)
}

func (c *Client) makeRequest(ctx context.Context, query string, response interface{}) error {
	start := time.Now()
	defer func() {
		c.metrics.RecordRequestDuration(time.Since(start))
	}()

	c.metrics.IncRequestsTotal()

	reqBody := models.GraphQLRequest{Query: query}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return errors.NewAPIParseError(err, "failed to marshal request")
	}

	url := fmt.Sprintf("%s?token=%s", c.config.URL, c.config.Token)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return errors.NewAPIRequestError(err, url)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return errors.NewAPIRequestError(err, url)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.NewAPIRequestError(fmt.Errorf("unexpected status code: %d", resp.StatusCode), url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.NewAPIRequestError(err, url)
	}

	err = json.Unmarshal(body, response)
	if err != nil {
		return errors.NewAPIParseError(err, string(body))
	}

	return nil
}
