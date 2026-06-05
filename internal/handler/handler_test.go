package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/voidrunr/go-metrix-server/internal/repository"
)

func TestUpdateGauge(t *testing.T) {
	storage := repository.NewMemStorage()
	h := NewUpdateHandler(storage)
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
	h := NewUpdateHandler(storage)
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
	h := NewUpdateHandler(storage)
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
	h := NewUpdateHandler(storage)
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
	h := NewUpdateHandler(storage)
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
	h := NewUpdateHandler(storage)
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
	h := NewUpdateHandler(storage)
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
