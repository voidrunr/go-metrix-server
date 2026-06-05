package repository

import "testing"

func TestUpdateGauge(t *testing.T) {
	s := NewMemStorage()

	err := s.UpdateGauge("testMetric", 123.456)
	if err != nil {
		t.Fatal(err)
	}

	val, err := s.GetGauge("testMetric")
	if err != nil {
		t.Fatal(err)
	}
	if val != 123.456 {
		t.Errorf("expected 123.456, got %f", val)
	}
}

func TestUpdateGaugeOverwrite(t *testing.T) {
	s := NewMemStorage()

	s.UpdateGauge("testMetric", 100.0)
	s.UpdateGauge("testMetric", 200.0)

	val, err := s.GetGauge("testMetric")
	if err != nil {
		t.Fatal(err)
	}
	if val != 200.0 {
		t.Errorf("expected 200.0, got %f", val)
	}
}

func TestUpdateCounter(t *testing.T) {
	s := NewMemStorage()

	err := s.UpdateCounter("testCounter", 10)
	if err != nil {
		t.Fatal(err)
	}

	val, err := s.GetCounter("testCounter")
	if err != nil {
		t.Fatal(err)
	}
	if val != 10 {
		t.Errorf("expected 10, got %d", val)
	}
}

func TestUpdateCounterAccumulate(t *testing.T) {
	s := NewMemStorage()

	s.UpdateCounter("testCounter", 10)
	s.UpdateCounter("testCounter", 20)
	s.UpdateCounter("testCounter", 30)

	val, err := s.GetCounter("testCounter")
	if err != nil {
		t.Fatal(err)
	}
	if val != 60 {
		t.Errorf("expected 60, got %d", val)
	}
}

func TestGetGaugeNotFound(t *testing.T) {
	s := NewMemStorage()

	_, err := s.GetGauge("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent gauge")
	}
}

func TestGetCounterNotFound(t *testing.T) {
	s := NewMemStorage()

	_, err := s.GetCounter("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent counter")
	}
}
