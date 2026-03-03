package collector

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("bgp_ipv6", func() Collector { return &bgpIPv6Collector{} })
}

type bgpIPv6Collector struct{}

func (c *bgpIPv6Collector) Name() string { return "bgp_ipv6" }
func (c *bgpIPv6Collector) Describe() string {
	return "IPv6 BGP peer status from show ipv6 bgp summary vrf all"
}

func (c *bgpIPv6Collector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show ipv6 bgp summary vrf all"}, "json")
	if err != nil {
		return fmt.Errorf("executing show ipv6 bgp summary vrf all: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show ipv6 bgp summary vrf all")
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
