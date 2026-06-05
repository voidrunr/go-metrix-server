package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/voidrunr/go-metrix-server/internal/repository"
)

func TestUpdateGauge(t *testing.T) {
	storage := repository.NewMemStorage()
	h := NewMetricsHandler(storage)
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := http.Post(server.URL+"/update/gauge/testMetric/123.456", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", resp.StatusCode)
	}

	val, err := storage.GetGauge("testMetric")
	if err != nil {
		t.Fatal(err)
	}
	if val != 123.456 {
		t.Errorf("expected 123.456, got %f", val)
	}
}

func TestUpdateCounter(t *testing.T) {
	storage := repository.NewMemStorage()
	h := NewMetricsHandler(storage)
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := http.Post(server.URL+"/update/counter/testCounter/789", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", resp.StatusCode)
	}

	val, err := storage.GetCounter("testCounter")
	if err != nil {
		t.Fatal(err)
	}
	if val != 789 {
		t.Errorf("expected 789, got %d", val)
	}
}

func TestUpdateInvalidGaugeValue(t *testing.T) {
	storage := repository.NewMemStorage()
	h := NewMetricsHandler(storage)
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := http.Post(server.URL+"/update/gauge/testMetric/abc", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request, got %d", resp.StatusCode)
	}
}

func TestUpdateInvalidCounterValue(t *testing.T) {
	storage := repository.NewMemStorage()
	h := NewMetricsHandler(storage)
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := http.Post(server.URL+"/update/counter/testCounter/abc", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request, got %d", resp.StatusCode)
	}
}

func TestUpdateInvalidType(t *testing.T) {
	storage := repository.NewMemStorage()
	h := NewMetricsHandler(storage)
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := http.Post(server.URL+"/update/invalid/testMetric/123", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request, got %d", resp.StatusCode)
	}
}

func TestUpdateMethodNotAllowed(t *testing.T) {
	storage := repository.NewMemStorage()
	h := NewMetricsHandler(storage)
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := http.Get(server.URL + "/update/gauge/testMetric/123")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("expected 405 Method Not Allowed, got %d", resp.StatusCode)
	}
}

func TestUpdateWrongPath(t *testing.T) {
	storage := repository.NewMemStorage()
	h := NewMetricsHandler(storage)
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := http.Post(server.URL+"/wrong/path", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 Not Found, got %d", resp.StatusCode)
	}
}

func TestGetGaugeValue(t *testing.T) {
	storage := repository.NewMemStorage()
	storage.UpdateGauge("testGauge", 42.5)
	h := NewMetricsHandler(storage)
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := http.Get(server.URL + "/value/gauge/testGauge")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", resp.StatusCode)
	}
}

func TestGetCounterValue(t *testing.T) {
	storage := repository.NewMemStorage()
	storage.UpdateCounter("testCounter", 100)
	h := NewMetricsHandler(storage)
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := http.Get(server.URL + "/value/counter/testCounter")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", resp.StatusCode)
	}
}

func TestGetMetricNotFound(t *testing.T) {
	storage := repository.NewMemStorage()
	h := NewMetricsHandler(storage)
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := http.Get(server.URL + "/value/gauge/unknown")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 Not Found, got %d", resp.StatusCode)
	}
}

func TestGetMetricInvalidType(t *testing.T) {
	storage := repository.NewMemStorage()
	h := NewMetricsHandler(storage)
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := http.Get(server.URL + "/value/invalid/someMetric")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 Not Found, got %d", resp.StatusCode)
	}
}

func TestListMetrics(t *testing.T) {
	storage := repository.NewMemStorage()
	storage.UpdateGauge("gauge1", 1.1)
	storage.UpdateGauge("gauge2", 2.2)
	storage.UpdateCounter("counter1", 10)
	h := NewMetricsHandler(storage)
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := http.Get(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", resp.StatusCode)
	}

	ct := resp.Header.Get("Content-Type")
	if ct != "text/html; charset=utf-8" {
		t.Errorf("expected text/html, got %s", ct)
	}
}
