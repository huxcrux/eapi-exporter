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
	Register("ospf", func() Collector { return &ospfCollector{} })
}

type ospfCollector struct{}

func (c *ospfCollector) Name() string { return "ospf" }
func (c *ospfCollector) Describe() string {
	return "OSPF neighbor status from show ip ospf neighbor vrf all"
}

var (
	ospfNeighborStateDesc = prometheus.NewDesc("eos_ospf_neighbor_state",
		"OSPF neighbor state (1=Full, 0=other)", []string{"vrf", "router_id", "interface", "state"}, nil)
	ospfNeighborCountDesc = prometheus.NewDesc("eos_ospf_neighbor_adjacency_count",
		"Total OSPF neighbor count per VRF", []string{"vrf"}, nil)
)

type showOSPFNeighbor struct {
	VRFs map[string]ospfVRF `json:"vrfs"`
}

type ospfVRF struct {
	InstList map[string]ospfInstance `json:"instList"`
}

type ospfInstance struct {
	OspfNeighborEntries []ospfNeighborEntry `json:"ospfNeighborEntries"`
}

type ospfNeighborEntry struct {
	RouterId       string `json:"routerId"`
	InterfaceName  string `json:"interfaceName"`
	AdjacencyState string `json:"adjacencyState"`
}

func (c *ospfCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show ip ospf neighbor vrf all"}, "json")
	if err != nil {
		return fmt.Errorf("executing show ip ospf neighbor: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show ip ospf neighbor")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling ospf neighbor result: %w", err)
	}
	var result showOSPFNeighbor
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling ospf neighbor: %w", err)
	}

	return collectOSPFFromResult(result, ch)
}

func collectOSPFFromResult(result showOSPFNeighbor, ch chan<- prometheus.Metric) error {
	for vrfName, vrf := range result.VRFs {
		neighborCount := 0.0
		for _, inst := range vrf.InstList {
			for _, neighbor := range inst.OspfNeighborEntries {
				stateVal := 0.0
				if strings.EqualFold(neighbor.AdjacencyState, "full") {
					stateVal = 1.0
				}
				ch <- prometheus.MustNewConstMetric(ospfNeighborStateDesc, prometheus.GaugeValue, stateVal,
					vrfName, neighbor.RouterId, neighbor.InterfaceName, neighbor.AdjacencyState)
				neighborCount++
			}
		}
		ch <- prometheus.MustNewConstMetric(ospfNeighborCountDesc, prometheus.GaugeValue, neighborCount, vrfName)
	}
	return nil
}
