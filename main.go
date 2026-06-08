package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"path", "status"},
	)

	httpRequestsDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "app_http_requests_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: []float64{0.05, 0.1, 0.2, 0.3, 0.5, 1.0},
		},
		[]string{"path"},
	)
)

func init() {
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestsDuration)
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func instrument(path string, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		handler(recorder, r)
		duration := time.Since(start).Seconds()
		status := strconv.Itoa(recorder.statusCode)

		httpRequestsTotal.WithLabelValues(path, status).Inc()
		httpRequestsDuration.WithLabelValues(path).Observe(duration)
	}
}

func fastHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "fast response")
}

func slowHandler(w http.ResponseWriter, r *http.Request) {
	time.Sleep(500 * time.Millisecond)
	fmt.Fprintln(w, "slow response")
}

func errorHandler(w http.ResponseWriter, r *http.Request) {
	if rand.Intn(100) < 30 {
		http.Error(w, "random error", http.StatusInternalServerError)
		return
	}

	fmt.Fprintln(w, "sometimes success")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

func newServer() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", instrument("/health", healthHandler))
	mux.HandleFunc("/fast", instrument("/fast", fastHandler))
	mux.HandleFunc("/slow", instrument("/slow", slowHandler))
	mux.HandleFunc("/error", instrument("/error", errorHandler))
	mux.Handle("/metrics", promhttp.Handler())

	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("server running on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, newServer()))
}
