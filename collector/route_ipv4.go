package collector

import (
	"context"
	"fmt"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("route_ipv4", func() Collector { return &routeIPv4Collector{} })
}

type routeIPv4Collector struct{}

func (c *routeIPv4Collector) Name() string { return "route_ipv4" }
func (c *routeIPv4Collector) Describe() string {
	return "IPv4 route summary from show ip route vrf all summary"
}

func (c *routeIPv4Collector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show ip route vrf all summary"}, "json")
	if err != nil {
		return fmt.Errorf("executing show ip route vrf all summary: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show ip route vrf all summary")
	}

	return collectRouteFromResult(resp.Result[0], "ipv4", ch)
}
