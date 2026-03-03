package collector

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestCollectInterfaceFromResultFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/interface_show_interfaces.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var result showInterfaces
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	// 17 metrics per interface + slack to avoid blocking on larger real fixtures.
	ch := make(chan prometheus.Metric, len(result.Interfaces)*20+64)
	if err := collectInterfaceFromResult(result, ch); err != nil {
		t.Fatalf("collectInterfaceFromResult failed: %v", err)
	}
	close(ch)

	var want []string
	for name, iface := range result.Interfaces {
		c := iface.InterfaceCounters
		statusVal := 0.0
		if iface.InterfaceStatus == "connected" {
			statusVal = 1.0
		}
		lbl := map[string]string{"interface": name, "description": iface.Description}
		want = append(want,
			renderMetricStr("eos_interface_status", map[string]string{
				"interface": name, "description": iface.Description, "status": iface.InterfaceStatus, "line_protocol": iface.LineProtocolStatus,
			}, statusVal),
			renderMetricStr("eos_interface_bandwidth_bps", lbl, float64(iface.Bandwidth)),
			renderMetricStr("eos_interface_mtu_bytes", lbl, float64(iface.Mtu)),
			renderMetricStr("eos_interface_last_status_change_timestamp_seconds", lbl, float64(int64(iface.LastStatusChangeTimestamp))),
			renderMetricStr("eos_interface_duplex", map[string]string{
				"interface": name, "description": iface.Description, "duplex": normalizeDuplex(iface.Duplex),
			}, 1),
			renderMetricStr("eos_interface_rx_bytes_total", lbl, float64(c.InOctets)),
			renderMetricStr("eos_interface_tx_bytes_total", lbl, float64(c.OutOctets)),
			renderMetricStr("eos_interface_rx_unicast_packets_total", lbl, float64(c.InUcastPkts)),
			renderMetricStr("eos_interface_tx_unicast_packets_total", lbl, float64(c.OutUcastPkts)),
			renderMetricStr("eos_interface_rx_multicast_packets_total", lbl, float64(c.InMulticastPkts)),
			renderMetricStr("eos_interface_tx_multicast_packets_total", lbl, float64(c.OutMulticastPkts)),
			renderMetricStr("eos_interface_rx_broadcast_packets_total", lbl, float64(c.InBroadcastPkts)),
			renderMetricStr("eos_interface_tx_broadcast_packets_total", lbl, float64(c.OutBroadcastPkts)),
			renderMetricStr("eos_interface_rx_errors_total", lbl, float64(c.TotalInErrors)),
			renderMetricStr("eos_interface_tx_errors_total", lbl, float64(c.TotalOutErrors)),
			renderMetricStr("eos_interface_rx_discards_total", lbl, float64(c.InDiscards)),
			renderMetricStr("eos_interface_tx_discards_total", lbl, float64(c.OutDiscards)),
			renderMetricStr("eos_interface_link_status_changes_total", lbl, float64(c.LinkStatusChanges)),
		)
	}

	assertMetrics(t, collectAll(ch), want)
}
