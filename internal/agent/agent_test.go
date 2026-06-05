package agent

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestUpdateMetricsCollectsGauges(t *testing.T) {
	a := New(2*time.Second, 10*time.Second, "http://localhost:8080")

	a.UpdateMetrics()

	a.mu.RLock()
	defer a.mu.RUnlock()

	expectedGauges := []string{
		"Alloc", "BuckHashSys", "Frees", "GCCPUFraction", "GCSys",
		"HeapAlloc", "HeapIdle", "HeapInuse", "HeapObjects", "HeapReleased",
		"HeapSys", "LastGC", "Lookups", "MCacheInuse", "MCacheSys",
		"MSpanInuse", "MSpanSys", "Mallocs", "NextGC", "NumForcedGC",
		"NumGC", "OtherSys", "PauseTotalNs", "StackInuse", "StackSys",
		"Sys", "TotalAlloc",
	}

	for _, name := range expectedGauges {
		if _, ok := a.gauges[name]; !ok {
			t.Errorf("expected gauge metric %s to be present", name)
		}
	}
}

func TestUpdateMetricsSetsRandomValue(t *testing.T) {
	a := New(2*time.Second, 10*time.Second, "http://localhost:8080")

	a.UpdateMetrics()

	a.mu.RLock()
	val, ok := a.gauges["RandomValue"]
	a.mu.RUnlock()

	if !ok {
		t.Fatal("expected RandomValue metric to be present")
	}
	if val < 0 || val >= 1 {
		t.Errorf("expected RandomValue in [0,1), got %f", val)
	}
}

func TestUpdateMetricsIncrementsPollCount(t *testing.T) {
	a := New(2*time.Second, 10*time.Second, "http://localhost:8080")

	a.UpdateMetrics()
	if a.pollCount != 1 {
		t.Errorf("expected pollCount 1, got %d", a.pollCount)
	}

	a.UpdateMetrics()
	if a.pollCount != 2 {
		t.Errorf("expected pollCount 2, got %d", a.pollCount)
	}

	a.UpdateMetrics()
	if a.pollCount != 3 {
		t.Errorf("expected pollCount 3, got %d", a.pollCount)
	}
}

func TestReportMetricsSendsRequests(t *testing.T) {
	var mu sync.Mutex
	var paths []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	a := New(2*time.Second, 10*time.Second, server.URL)

	a.UpdateMetrics()

	a.ReportMetrics()

	mu.Lock()
	count := len(paths)
	mu.Unlock()

	expectedCount := len(a.gauges) + 1
	if count != expectedCount {
		t.Errorf("expected %d requests, got %d", expectedCount, count)
	}
}

func TestReportMetricsCorrectPaths(t *testing.T) {
	var mu sync.Mutex
	var paths []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	a := New(2*time.Second, 10*time.Second, server.URL)

	a.UpdateMetrics()

	a.ReportMetrics()

	mu.Lock()
	defer mu.Unlock()

	hasPollCount := false
	for _, p := range paths {
		if !strings.HasPrefix(p, "/update/") {
			t.Errorf("expected path starting with /update/, got %s", p)
		}
		if strings.HasPrefix(p, "/update/counter/PollCount/") {
			hasPollCount = true
		}
	}
	if !hasPollCount {
		t.Error("expected PollCount metric in reported paths")
	}
}

func TestConcurrentSafety(t *testing.T) {
	a := New(2*time.Second, 10*time.Second, "http://localhost:8080")

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a.UpdateMetrics()
		}()
	}
	wg.Wait()

	if a.pollCount != 10 {
		t.Errorf("expected pollCount 10 after 10 concurrent updates, got %d", a.pollCount)
	}
}
