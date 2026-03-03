package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	// Import all collectors to trigger their init() registration.
	_ "github.com/huxcrux/eapi-exporter/collector"
	"github.com/huxcrux/eapi-exporter/config"
	"github.com/huxcrux/eapi-exporter/handler"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	version = "dev"
	commit  = "none"
)

func main() {
	configPath := flag.String("config", "config.yaml", "Path to configuration file")
	listenAddr := flag.String("listen", "", "Listen address (overrides config file)")
	showVersion := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("eapi-exporter %s (%s)\n", version, commit)
		os.Exit(0)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	addr := cfg.Listen
	if *listenAddr != "" {
		addr = *listenAddr
	}

	slog.Info("starting eapi-exporter", "version", version, "listen", addr)

	http.Handle("/metrics", promhttp.Handler())
	http.HandleFunc("/probe", handler.ProbeHandler(cfg))
	http.HandleFunc("/", handler.IndexHandler())

	if err := http.ListenAndServe(addr, nil); err != nil {
		slog.Error("http server error", "error", err)
		os.Exit(1)
	}
}
