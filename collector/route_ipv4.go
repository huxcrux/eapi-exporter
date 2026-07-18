package collector

import (
	"context"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("route_ipv4", func() Collector { return &routeIPv4Collector{} })
}

type routeIPv4Collector struct{}

var routeIPv4CommandCandidates = []string{
	"show ip route vrf all summary",
	"show ip route summary",
}

func (c *routeIPv4Collector) Name() string { return "route_ipv4" }
func (c *routeIPv4Collector) Describe() string {
	return "IPv4 route summary with legacy EOS fallback"
}

func (c *routeIPv4Collector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	return collectRouteWithFallback(node, routeIPv4CommandCandidates, "ipv4", ch)
}
