package collector

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("reload", func() Collector { return &reloadCollector{} })
}

type reloadCollector struct{}

func (c *reloadCollector) Name() string     { return "reload" }
func (c *reloadCollector) Describe() string { return "Last reload cause from show reload cause" }

var (
	reloadCauseDesc = prometheus.NewDesc("eos_reload_cause_info",
		"Most recent reload cause (info metric, always 1)", []string{"description"}, nil)
)

type showReloadCause struct {
	ResetCauses []reloadCauseEntry `json:"resetCauses"`
}

type reloadCauseEntry struct {
	Description string `json:"description"`
}

func (c *reloadCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show reload cause"}, "json")
	if err != nil {
		return fmt.Errorf("executing show reload cause: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show reload cause")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling reload cause result: %w", err)
	}
	var result showReloadCause
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling reload cause: %w", err)
	}

	return collectReloadFromResult(result, ch)
}

func collectReloadFromResult(result showReloadCause, ch chan<- prometheus.Metric) error {
	if len(result.ResetCauses) > 0 && result.ResetCauses[0].Description != "" {
		ch <- prometheus.MustNewConstMetric(reloadCauseDesc, prometheus.GaugeValue, 1, result.ResetCauses[0].Description)
	}
	return nil
}
