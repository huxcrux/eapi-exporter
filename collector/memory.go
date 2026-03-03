package collector

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aristanetworks/goeapi"
	eapimodule "github.com/aristanetworks/goeapi/module"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("memory", func() Collector { return &memoryCollector{} })
}

type memoryCollector struct{}

func (c *memoryCollector) Name() string     { return "memory" }
func (c *memoryCollector) Describe() string { return "System memory statistics from show version" }

var (
	memTotalDesc = prometheus.NewDesc("eos_memory_total_bytes", "Total memory in bytes", nil, nil)
	memFreeDesc  = prometheus.NewDesc("eos_memory_free_bytes", "Free memory in bytes", nil, nil)
	infoDesc     = prometheus.NewDesc("eos_info", "Switch information", []string{"version", "model", "serial", "mac", "hw_revision"}, nil)
)

type showVersion = eapimodule.ShowVersion

func (c *memoryCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show version"}, "json")
	if err != nil {
		return fmt.Errorf("executing show version: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show version")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling version result: %w", err)
	}
	var result showVersion
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling version: %w", err)
	}

	return collectMemoryFromResult(result, ch)
}

func collectMemoryFromResult(result showVersion, ch chan<- prometheus.Metric) error {
	ch <- prometheus.MustNewConstMetric(memTotalDesc, prometheus.GaugeValue, float64(result.MemTotal)*1024)
	ch <- prometheus.MustNewConstMetric(memFreeDesc, prometheus.GaugeValue, float64(result.MemFree)*1024)
	ch <- prometheus.MustNewConstMetric(infoDesc, prometheus.GaugeValue, 1,
		result.Version, result.ModelName, result.SerialNumber, result.SystemMacAddress, result.HardwareRevision)
	return nil
}
