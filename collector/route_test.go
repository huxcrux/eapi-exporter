package collector

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestCollectRouteFromResultIPv4Fixture(t *testing.T) {
	data, err := os.ReadFile("testdata/route_ipv4_show_ip_route_summary_vrf_all.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	ch := make(chan prometheus.Metric, 16)
	if err := collectRouteFromResult(result, "ipv4", ch); err != nil {
		t.Fatalf("collectRouteFromResult failed: %v", err)
	}
	close(ch)

	assertMetrics(t, collectAll(ch), []string{
		renderMetricStr("eos_route_total", map[string]string{"vrf": "default", "af": "ipv4"}, 29),
		renderMetricStr("eos_route_connected", map[string]string{"vrf": "default", "af": "ipv4"}, 1),
		renderMetricStr("eos_route_static", map[string]string{"vrf": "default", "af": "ipv4"}, 0),
		renderMetricStr("eos_route_bgp", map[string]string{"vrf": "default", "af": "ipv4"}, 0),
		renderMetricStr("eos_route_ospf", map[string]string{"vrf": "default", "af": "ipv4"}, 0),
	})
}

func TestCollectRouteFromResultIPv6Fixture(t *testing.T) {
	data, err := os.ReadFile("testdata/route_ipv6_show_ipv6_route_summary_vrf_all.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	ch := make(chan prometheus.Metric, 16)
	if err := collectRouteFromResult(result, "ipv6", ch); err != nil {
		t.Fatalf("collectRouteFromResult failed: %v", err)
	}
	close(ch)

	assertMetrics(t, collectAll(ch), []string{
		renderMetricStr("eos_route_total", map[string]string{"vrf": "default", "af": "ipv6"}, 231641),
		renderMetricStr("eos_route_connected", map[string]string{"vrf": "default", "af": "ipv6"}, 8),
		renderMetricStr("eos_route_static", map[string]string{"vrf": "default", "af": "ipv6"}, 4),
		renderMetricStr("eos_route_bgp", map[string]string{"vrf": "default", "af": "ipv6"}, 231524),
		renderMetricStr("eos_route_ospf", map[string]string{"vrf": "default", "af": "ipv6"}, 0),
	})
}


func TestRouteCommandCandidatesIncludeLegacyFallbacks(t *testing.T) {
	if got, want := routeIPv4CommandCandidates[len(routeIPv4CommandCandidates)-1], "show ip route summary"; got != want {
		t.Fatalf("IPv4 legacy fallback = %q, want %q", got, want)
	}
	if got, want := routeIPv6CommandCandidates[len(routeIPv6CommandCandidates)-1], "show ipv6 route summary"; got != want {
		t.Fatalf("IPv6 legacy fallback = %q, want %q", got, want)
	}
}
