package collector

import (
	"context"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("route_ipv6", func() Collector { return &routeIPv6Collector{} })
}

type routeIPv6Collector struct{}

var routeIPv6CommandCandidates = []string{
	"show ipv6 route vrf all summary",
	"show ipv6 route summary",
}

func (c *routeIPv6Collector) Name() string { return "route_ipv6" }
func (c *routeIPv6Collector) Describe() string {
	return "IPv6 route summary with legacy EOS fallback"
}

func (c *routeIPv6Collector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	return collectRouteWithFallback(node, routeIPv6CommandCandidates, "ipv6", ch)
}
