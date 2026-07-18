package collector

import (
	"fmt"
	"strings"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	routeTotalDesc = prometheus.NewDesc("eos_route_total",
		"Total number of routes", []string{"vrf", "af"}, nil)
	routeConnectedDesc = prometheus.NewDesc("eos_route_connected",
		"Number of connected routes", []string{"vrf", "af"}, nil)
	routeStaticDesc = prometheus.NewDesc("eos_route_static",
		"Number of static routes", []string{"vrf", "af"}, nil)
	routeBGPDesc = prometheus.NewDesc("eos_route_bgp",
		"Number of BGP-learned routes", []string{"vrf", "af"}, nil)
	routeOSPFDesc = prometheus.NewDesc("eos_route_ospf",
		"Number of OSPF-learned routes", []string{"vrf", "af"}, nil)
)

type routeSummary struct {
	total     float64
	connected float64
	static    float64
	bgp       float64
	ospf      float64
}

func collectRouteWithFallback(node *goeapi.Node, commands []string, af string, ch chan<- prometheus.Metric) error {
	failures := make([]string, 0, len(commands))
	for _, command := range commands {
		resp, err := node.RunCommands([]string{command}, "json")
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", command, err))
			continue
		}
		if len(resp.Result) == 0 {
			failures = append(failures, fmt.Sprintf("%s: empty response", command))
			continue
		}
		if err := collectRouteFromResult(resp.Result[0], af, ch); err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", command, err))
			continue
		}
		return nil
	}

	return fmt.Errorf("executing %s route summary commands: %s", af, strings.Join(failures, "; "))
}

func collectRouteFromResult(result map[string]interface{}, af string, ch chan<- prometheus.Metric) error {
	combined := map[string]*routeSummary{}

	vrfs, ok := result["vrfs"].(map[string]interface{})
	if !ok {
		// Flat (non-VRF) response shape.
		addRouteSummaryVrf(combined, "default", result)
	} else {
		for vrfName, vrfEntry := range vrfs {
			vrf, ok := vrfEntry.(map[string]interface{})
			if !ok {
				continue
			}
			addRouteSummaryVrf(combined, vrfName, vrf)
		}
	}

	for vrfName, summary := range combined {
		emitRouteSummary(ch, vrfName, af, summary)
	}

	return nil
}

func addRouteSummaryVrf(combined map[string]*routeSummary, vrfName string, data map[string]interface{}) {
	summary := combined[vrfName]
	if summary == nil {
		summary = &routeSummary{}
		combined[vrfName] = summary
	}

	totalRoutes, _ := toFloat64(data["totalRoutes"])
	summary.total += totalRoutes

	connected, okConnected := getFloat(data, "connected")
	staticRoutes, okStatic := getFloat(data, "static")
	bgpRoutes, okBGP := getFlatBGP(data)
	ospfRoutes, okOSPF := getFlatOSPF(data)

	// Backward-compatible shape:
	// {"routes":{"connected":...,"static":...,"bgp":...,"ospf":...}}
	if routes, ok := data["routes"].(map[string]interface{}); ok {
		if !okConnected {
			connected, _ = getFloat(routes, "connected")
		}
		if !okStatic {
			staticRoutes, _ = getFloat(routes, "static")
		}
		if !okBGP {
			bgpRoutes, _ = getFloat(routes, "bgp")
		}
		if !okOSPF {
			ospf, _ := getFloat(routes, "ospf")
			ospfInter, _ := getFloat(routes, "ospfInter")
			ospfIntra, _ := getFloat(routes, "ospfIntra")
			ospfExternal, _ := getFloat(routes, "ospfExternal")
			ospfRoutes = ospf + ospfInter + ospfIntra + ospfExternal
		}
	}

	summary.connected += connected
	summary.static += staticRoutes
	summary.bgp += bgpRoutes
	summary.ospf += ospfRoutes
}

func emitRouteSummary(ch chan<- prometheus.Metric, vrfName, af string, summary *routeSummary) {
	ch <- prometheus.MustNewConstMetric(routeTotalDesc, prometheus.GaugeValue, summary.total, vrfName, af)
	ch <- prometheus.MustNewConstMetric(routeConnectedDesc, prometheus.GaugeValue, summary.connected, vrfName, af)
	ch <- prometheus.MustNewConstMetric(routeStaticDesc, prometheus.GaugeValue, summary.static, vrfName, af)
	ch <- prometheus.MustNewConstMetric(routeBGPDesc, prometheus.GaugeValue, summary.bgp, vrfName, af)
	ch <- prometheus.MustNewConstMetric(routeOSPFDesc, prometheus.GaugeValue, summary.ospf, vrfName, af)
}

func getFloat(m map[string]interface{}, key string) (float64, bool) {
	v, exists := m[key]
	if !exists {
		return 0, false
	}
	n, err := toFloat64(v)
	if err != nil {
		return 0, false
	}
	return n, true
}

func getFlatBGP(data map[string]interface{}) (float64, bool) {
	// Newer summary shape examples:
	// "bgpCounts":{"bgpTotal":123}
	// "bgpCounts6":{"bgpTotal":123}
	for _, key := range []string{"bgpCounts", "bgpCounts6"} {
		if totals, ok := data[key].(map[string]interface{}); ok {
			if v, ok := getFloat(totals, "bgpTotal"); ok {
				return v, true
			}
		}
	}
	return 0, false
}

func getFlatOSPF(data map[string]interface{}) (float64, bool) {
	// EOS may expose:
	// ospfCounts / ospfCounts6 / ospfv3Counts, with protocol-specific totals.
	for _, key := range []string{"ospfCounts", "ospfCounts6", "ospfv3Counts"} {
		if totals, ok := data[key].(map[string]interface{}); ok {
			for _, totalKey := range []string{"ospfTotal", "ospfv3Total"} {
				if v, ok := getFloat(totals, totalKey); ok {
					return v, true
				}
			}
			// Fallback: sum protocol components if total key not present.
			sum := 0.0
			found := false
			for k, raw := range totals {
				kl := strings.ToLower(k)
				if strings.Contains(kl, "intra") || strings.Contains(kl, "inter") ||
					strings.Contains(kl, "external") || strings.HasSuffix(kl, "total") {
					if n, err := toFloat64(raw); err == nil {
						sum += n
						found = true
					}
				}
			}
			if found {
				return sum, true
			}
		}
	}
	return 0, false
}
