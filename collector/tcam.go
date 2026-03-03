package collector

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("tcam", func() Collector { return &tcamCollector{} })
}

type tcamCollector struct{}

func (c *tcamCollector) Name() string     { return "tcam" }
func (c *tcamCollector) Describe() string { return "TCAM hardware capacity from show hardware capacity" }

var (
	tcamUsedDesc = prometheus.NewDesc("eos_tcam_table_used", "TCAM table entries used",
		[]string{"table", "chip", "feature"}, nil)
	tcamMaxDesc = prometheus.NewDesc("eos_tcam_table_max", "TCAM table max entries",
		[]string{"table", "chip", "feature"}, nil)
)

type showHardwareCapacity struct {
	Tables []tcamTable `json:"tables"`
}

type tcamTable struct {
	Table    string  `json:"table"`
	Chip     string  `json:"chip"`
	Feature  string  `json:"feature"`
	Used     float64 `json:"used"`
	MaxLimit float64 `json:"maxLimit"`
}

func (c *tcamCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show hardware capacity"}, "json")
	if err != nil {
		return fmt.Errorf("executing show hardware capacity: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show hardware capacity")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling hardware capacity result: %w", err)
	}
	var result showHardwareCapacity
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling hardware capacity: %w", err)
	}

	return collectTCAMFromResult(result, ch)
}

func collectTCAMFromResult(result showHardwareCapacity, ch chan<- prometheus.Metric) error {
	for _, t := range result.Tables {
		ch <- prometheus.MustNewConstMetric(tcamUsedDesc, prometheus.GaugeValue, t.Used, t.Table, t.Chip, t.Feature)
		ch <- prometheus.MustNewConstMetric(tcamMaxDesc, prometheus.GaugeValue, t.MaxLimit, t.Table, t.Chip, t.Feature)
	}
	return nil
}
