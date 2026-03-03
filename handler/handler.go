package handler

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/aristanetworks/goeapi"
	"github.com/huxcrux/eapi-exporter/collector"
	"github.com/huxcrux/eapi-exporter/config"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	scrapeDurationDesc = prometheus.NewDesc("eos_scrape_duration_seconds",
		"Duration of the scrape in seconds", []string{"module"}, nil)
	scrapeSuccessDesc = prometheus.NewDesc("eos_scrape_success",
		"Whether the scrape was successful (1=success, 0=failure)", []string{"module"}, nil)
	upDesc = prometheus.NewDesc("eos_up",
		"Whether the target is reachable (1=up, 0=down)", nil, nil)
)

// ProbeHandler returns an HTTP handler that probes Arista switches.
func ProbeHandler(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target := r.URL.Query().Get("target")
		if target == "" {
			http.Error(w, "missing 'target' parameter", http.StatusBadRequest)
			return
		}

		modulesParam := r.URL.Query().Get("modules")
		requestedModules := parseModules(modulesParam)

		tc := cfg.ForTarget(target)

		node, err := goeapi.Connect(tc.Transport, tc.Host(), tc.Username, tc.Password, tc.Port)
		if err != nil {
			slog.Error("failed to connect to target", "target", target, "error", err)
			registry := prometheus.NewRegistry()
			registry.MustRegister(&staticCollector{metrics: []prometheus.Metric{
				prometheus.MustNewConstMetric(upDesc, prometheus.GaugeValue, 0),
			}})
			h := promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
			h.ServeHTTP(w, r)
			return
		}

		ctx := r.Context()
		metrics := []prometheus.Metric{
			prometheus.MustNewConstMetric(upDesc, prometheus.GaugeValue, 1),
		}

		for _, name := range requestedModules {
			c, ok := collector.Get(name)
			if !ok {
				slog.Warn("unknown collector module", "module", name)
				continue
			}

			moduleMetrics, duration, success := runCollector(ctx, c, node)
			metrics = append(metrics, moduleMetrics...)
			metrics = append(metrics,
				prometheus.MustNewConstMetric(scrapeDurationDesc, prometheus.GaugeValue, duration, name),
				prometheus.MustNewConstMetric(scrapeSuccessDesc, prometheus.GaugeValue, success, name),
			)
		}

		registry := prometheus.NewRegistry()
		registry.MustRegister(&staticCollector{metrics: metrics})
		h := promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
		h.ServeHTTP(w, r)
	}
}

func runCollector(ctx context.Context, c collector.Collector, node *goeapi.Node) ([]prometheus.Metric, float64, float64) {
	ch := make(chan prometheus.Metric, 1000)
	start := time.Now()

	go func() {
		defer close(ch)
		if err := c.Collect(ctx, node, ch); err != nil {
			slog.Error("collector failed", "collector", c.Name(), "error", err)
		}
	}()

	var metrics []prometheus.Metric
	for m := range ch {
		metrics = append(metrics, m)
	}

	duration := time.Since(start).Seconds()
	success := 1.0
	if len(metrics) == 0 {
		success = 0.0
	}

	return metrics, duration, success
}

func parseModules(param string) []string {
	if param == "" || param == "all" {
		return collector.List()
	}
	var modules []string
	for _, m := range strings.Split(param, ",") {
		m = strings.TrimSpace(m)
		if m != "" {
			modules = append(modules, m)
		}
	}
	return modules
}

// staticCollector implements prometheus.Collector for a pre-built set of metrics.
type staticCollector struct {
	metrics []prometheus.Metric
}

func (s *staticCollector) Describe(ch chan<- *prometheus.Desc) {
	// Unchecked collector - we send no descriptors.
}

func (s *staticCollector) Collect(ch chan<- prometheus.Metric) {
	for _, m := range s.metrics {
		ch <- m
	}
}

// IndexHandler returns a simple landing page.
func IndexHandler() http.HandlerFunc {
	availableModules := collector.List()
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<html>
<head><title>Arista eAPI Exporter</title></head>
<body>
<h1>Arista eAPI Exporter</h1>
<p><a href="/metrics">Exporter Metrics</a></p>
<p>Probe endpoint: <code>/probe?target=SWITCH&modules=MODULE1,MODULE2</code></p>
<p>Available modules: %s</p>
</body>
</html>`, strings.Join(availableModules, ", "))
	}
}
