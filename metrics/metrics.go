package metrics

import (
	"sync/atomic"
	"time"
)

type Metrics interface {
	IncRequestsTotal()
	IncRequestsSuccess()
	IncRequestsFailed()
	RecordRequestDuration(duration time.Duration)
	SetCategoriesCount(count int)
	SetProductsCount(count int)
	SetNewProductsCount(count int)
	GetStats() map[string]int64
}

type metrics struct {
	requestsTotal    int64
	requestsSuccess  int64
	requestsFailed   int64
	requestDuration  int64
	categoriesCount  int64
	productsCount    int64
	newProductsCount int64
}

func New() Metrics {
	return &metrics{}
}

func (m *metrics) IncRequestsTotal() {
	atomic.AddInt64(&m.requestsTotal, 1)
}

func (m *metrics) IncRequestsSuccess() {
	atomic.AddInt64(&m.requestsSuccess, 1)
}

func (m *metrics) IncRequestsFailed() {
	atomic.AddInt64(&m.requestsFailed, 1)
}

func (m *metrics) RecordRequestDuration(duration time.Duration) {
	atomic.StoreInt64(&m.requestDuration, duration.Milliseconds())
}

func (m *metrics) SetCategoriesCount(count int) {
	atomic.StoreInt64(&m.categoriesCount, int64(count))
}

func (m *metrics) SetProductsCount(count int) {
	atomic.StoreInt64(&m.productsCount, int64(count))
}

func (m *metrics) SetNewProductsCount(count int) {
	atomic.StoreInt64(&m.newProductsCount, int64(count))
}

func (m *metrics) GetStats() map[string]int64 {
	return map[string]int64{
		"requests_total":     atomic.LoadInt64(&m.requestsTotal),
		"requests_success":   atomic.LoadInt64(&m.requestsSuccess),
		"requests_failed":    atomic.LoadInt64(&m.requestsFailed),
		"request_duration":   atomic.LoadInt64(&m.requestDuration),
		"categories_count":   atomic.LoadInt64(&m.categoriesCount),
		"products_count":     atomic.LoadInt64(&m.productsCount),
		"new_products_count": atomic.LoadInt64(&m.newProductsCount),
	}
}
