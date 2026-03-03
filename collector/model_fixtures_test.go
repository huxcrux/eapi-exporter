package collector

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestCollectMemoryFromResultFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/memory_show_version.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var result showVersion
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	ch := make(chan prometheus.Metric, 10)
	if err := collectMemoryFromResult(result, ch); err != nil {
		t.Fatalf("collectMemoryFromResult failed: %v", err)
	}
	close(ch)

	assertMetrics(t, collectAll(ch), []string{
		renderMetricStr("eos_memory_total_bytes", nil, float64(result.MemTotal)*1024),
		renderMetricStr("eos_memory_free_bytes", nil, float64(result.MemFree)*1024),
		renderMetricStr("eos_info", map[string]string{
			"version":     result.Version,
			"model":       result.ModelName,
			"serial":      result.SerialNumber,
			"mac":         result.SystemMacAddress,
			"hw_revision": result.HardwareRevision,
		}, 1),
	})
}

func TestCollectNTPFromResultFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/ntp_show_ntp_status.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var result showNTPStatus
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	ch := make(chan prometheus.Metric, 10)
	if err := collectNTPFromResult(result, ch); err != nil {
		t.Fatalf("collectNTPFromResult failed: %v", err)
	}
	close(ch)

	assertMetrics(t, collectAll(ch), []string{
		renderMetricStr("eos_ntp_synchronized", nil, 1),
		renderMetricStr("eos_ntp_stratum", nil, float64(result.Stratum)),
		renderMetricStr("eos_ntp_clock_offset_seconds", nil, float64(result.ClockOffset)),
		renderMetricStr("eos_ntp_root_dispersion_seconds", nil, float64(result.RootDispersion)),
	})
}

func TestCollectLLDPFromResultFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/lldp_show_lldp_neighbors.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var result showLLDPNeighbors
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	ch := make(chan prometheus.Metric, 100)
	if err := collectLLDPFromResult(result, ch); err != nil {
		t.Fatalf("collectLLDPFromResult failed: %v", err)
	}
	close(ch)

	var want []string
	want = append(want, renderMetricStr("eos_lldp_neighbor_count", nil, float64(len(result.LLDPNeighbors))))
	for _, n := range result.LLDPNeighbors {
		want = append(want, renderMetricStr("eos_lldp_neighbor_info", map[string]string{
			"local_port":      n.Port,
			"neighbor_device": n.NeighborDevice,
			"neighbor_port":   n.NeighborPort,
		}, 1))
	}

	assertMetrics(t, collectAll(ch), want)
}

func TestCollectOSPFFromResultFixtureEmpty(t *testing.T) {
	data, err := os.ReadFile("testdata/ospf_show_ip_ospf_neighbor_vrf_all.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var result showOSPFNeighbor
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	ch := make(chan prometheus.Metric, 10)
	if err := collectOSPFFromResult(result, ch); err != nil {
		t.Fatalf("collectOSPFFromResult failed: %v", err)
	}
	close(ch)

	assertMetrics(t, collectAll(ch), nil)
}

func TestCollectTemperatureFromResultFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/temperature_show_environment_temperature.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var result showTemperature
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	ch := make(chan prometheus.Metric, len(result.TempSensors)*5+4)
	if err := collectTemperatureFromResult(result, ch); err != nil {
		t.Fatalf("collectTemperatureFromResult failed: %v", err)
	}
	close(ch)

	got := collectAll(ch)
	if len(got) == 0 {
		t.Fatalf("expected temperature metrics, got none")
	}
}
