package handler

import (
	"html/template"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/voidrunr/go-metrix-server/internal/model"
	"github.com/voidrunr/go-metrix-server/internal/repository"
)

type MetricsHandler struct {
	storage repository.Storage
	tmpl    *template.Template
}

func NewMetricsHandler(storage repository.Storage) http.Handler {
	h := &MetricsHandler{
		storage: storage,
		tmpl: template.Must(template.New("metrics").Parse(`
<!DOCTYPE html>
<html>
<head><title>Metrics</title></head>
<body>
	<h1>Metrics</h1>
	<h2>Gauges</h2>
	<ul>
	{{range $name, $value := .Gauges}}
		<li>{{$name}}: {{$value}}</li>
	{{end}}
	</ul>
	<h2>Counters</h2>
	<ul>
	{{range $name, $value := .Counters}}
		<li>{{$name}}: {{$value}}</li>
	{{end}}
	</ul>
</body>
</html>
`)),
	}

	r := chi.NewRouter()
	r.Get("/", h.ListMetrics)
	r.Post("/update/{type}/{name}/{value}", h.UpdateMetric)
	r.Get("/value/{type}/{name}", h.GetMetric)

	return r
}

func (h *MetricsHandler) UpdateMetric(w http.ResponseWriter, r *http.Request) {
	metricType := chi.URLParam(r, "type")
	metricName := chi.URLParam(r, "name")
	metricValue := chi.URLParam(r, "value")

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	switch metricType {
	case models.Gauge:
		value, err := strconv.ParseFloat(metricValue, 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := h.storage.UpdateGauge(metricName, value); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)

	case models.Counter:
		value, err := strconv.ParseInt(metricValue, 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := h.storage.UpdateCounter(metricName, value); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)

	default:
		w.WriteHeader(http.StatusBadRequest)
	}
}

func (h *MetricsHandler) GetMetric(w http.ResponseWriter, r *http.Request) {
	metricType := chi.URLParam(r, "type")
	metricName := chi.URLParam(r, "name")

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	switch metricType {
	case models.Gauge:
		value, err := h.storage.GetGauge(metricName)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Write([]byte(strconv.FormatFloat(value, 'f', -1, 64)))

	case models.Counter:
		value, err := h.storage.GetCounter(metricName)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Write([]byte(strconv.FormatInt(value, 10)))

	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (h *MetricsHandler) ListMetrics(w http.ResponseWriter, r *http.Request) {
	gauges, err := h.storage.GetAllGauges()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	counters, err := h.storage.GetAllCounters()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	h.tmpl.Execute(w, struct {
		Gauges   map[string]float64
		Counters map[string]int64
	}{Gauges: gauges, Counters: counters})
}
