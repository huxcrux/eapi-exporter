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
	Register("lldp", func() Collector { return &lldpCollector{} })
}

type lldpCollector struct{}

func (c *lldpCollector) Name() string     { return "lldp" }
func (c *lldpCollector) Describe() string { return "LLDP neighbor information from show lldp neighbors" }

var (
	lldpNeighborCountDesc = prometheus.NewDesc("eos_lldp_neighbor_count",
		"Total number of LLDP neighbors", nil, nil)
	lldpNeighborInfoDesc = prometheus.NewDesc("eos_lldp_neighbor_info",
		"LLDP neighbor info (always 1)", []string{"local_port", "neighbor_device", "neighbor_port"}, nil)
)

type showLLDPNeighbors = eapimodule.ShowLLDPNeighbors

func (c *lldpCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show lldp neighbors"}, "json")
	if err != nil {
		return fmt.Errorf("executing show lldp neighbors: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show lldp neighbors")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling lldp neighbors result: %w", err)
	}
	var result showLLDPNeighbors
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling lldp neighbors: %w", err)
	}

	return collectLLDPFromResult(result, ch)
}

func collectLLDPFromResult(result showLLDPNeighbors, ch chan<- prometheus.Metric) error {
	ch <- prometheus.MustNewConstMetric(lldpNeighborCountDesc, prometheus.GaugeValue, float64(len(result.LLDPNeighbors)))
	for _, n := range result.LLDPNeighbors {
		ch <- prometheus.MustNewConstMetric(lldpNeighborInfoDesc, prometheus.GaugeValue, 1,
			n.Port, n.NeighborDevice, n.NeighborPort)
	}
	return nil
}
