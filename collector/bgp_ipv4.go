package collector

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("bgp_ipv4", func() Collector { return &bgpIPv4Collector{} })
}

type bgpIPv4Collector struct{}

func (c *bgpIPv4Collector) Name() string { return "bgp_ipv4" }
func (c *bgpIPv4Collector) Describe() string {
	return "IPv4 BGP peer status from show ip bgp summary vrf all"
}

func (c *bgpIPv4Collector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show ip bgp summary vrf all"}, "json")
	if err != nil {
		return fmt.Errorf("executing show ip bgp summary vrf all: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show ip bgp summary vrf all")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling bgp summary result: %w", err)
	}
	var result showIPBGPSummary
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling bgp summary: %w", err)
	}

	return collectBGPFromResult(result, ch)
}
