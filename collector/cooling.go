package collector

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("cooling", func() Collector { return &coolingCollector{} })
}

type coolingCollector struct{}

func (c *coolingCollector) Name() string     { return "cooling" }
func (c *coolingCollector) Describe() string { return "Fan status from EOS environment commands" }

var (
	fanStatusDesc = prometheus.NewDesc("eos_fan_status",
		"Fan status (1=ok, 0=failed)", []string{"fan_tray", "fan"}, nil)
	fanSpeedDesc = prometheus.NewDesc("eos_fan_speed_pct",
		"Fan speed as percentage", []string{"fan_tray", "fan"}, nil)
)

type showCooling struct {
	FanTraySlots []fanTraySlot `json:"fanTraySlots"`
}

type fanTraySlot struct {
	Label string     `json:"label"`
	Fans  []fanEntry `json:"fans"`
}

type fanEntry struct {
	Label  string  `json:"label"`
	Status string  `json:"status"`
	Speed  float64 `json:"speed"`
}

func (c *coolingCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show system environment cooling"}, "json")
	if err != nil {
		return fmt.Errorf("executing show system environment cooling: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show system environment cooling")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling cooling result: %w", err)
	}
	var result showCooling
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling cooling: %w", err)
	}

	return collectCoolingFromResult(result, ch)
}

func collectCoolingFromResult(result showCooling, ch chan<- prometheus.Metric) error {
	for _, slot := range result.FanTraySlots {
		for _, fan := range slot.Fans {
			statusVal := 0.0
			if fan.Status == "ok" {
				statusVal = 1.0
			}
			ch <- prometheus.MustNewConstMetric(fanStatusDesc, prometheus.GaugeValue, statusVal, slot.Label, fan.Label)
			ch <- prometheus.MustNewConstMetric(fanSpeedDesc, prometheus.GaugeValue, fan.Speed, slot.Label, fan.Label)
		}
	}
	return nil
}
