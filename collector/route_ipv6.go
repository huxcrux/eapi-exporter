package collector

import (
	"context"
	"fmt"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("route_ipv6", func() Collector { return &routeIPv6Collector{} })
}

type routeIPv6Collector struct{}

func (c *routeIPv6Collector) Name() string { return "route_ipv6" }
func (c *routeIPv6Collector) Describe() string {
	return "IPv6 route summary from show ipv6 route vrf all summary"
}

func (c *routeIPv6Collector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show ipv6 route vrf all summary"}, "json")
	if err != nil {
		return fmt.Errorf("executing show ipv6 route vrf all summary: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show ipv6 route vrf all summary")
	}

	return collectRouteFromResult(resp.Result[0], "ipv6", ch)
}
