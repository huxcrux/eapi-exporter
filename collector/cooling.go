package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("cooling", func() Collector { return &coolingCollector{} })
}

type coolingCollector struct{}

var coolingCommandCandidates = []string{
	"show system environment cooling",
	"show environment cooling",
}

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
	var failures []string
	for _, command := range coolingCommandCandidates {
		resp, err := node.RunCommands([]string{command}, "json")
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", command, err))
			continue
		}
		if len(resp.Result) == 0 {
			failures = append(failures, fmt.Sprintf("%s: empty response", command))
			continue
		}

		raw, err := json.Marshal(resp.Result[0])
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: marshaling result: %v", command, err))
			continue
		}
		var result showCooling
		if err := json.Unmarshal(raw, &result); err != nil {
			failures = append(failures, fmt.Sprintf("%s: unmarshaling result: %v", command, err))
			continue
		}

		return collectCoolingFromResult(result, ch)
	}

	return fmt.Errorf("executing cooling commands: %s", strings.Join(failures, "; "))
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
