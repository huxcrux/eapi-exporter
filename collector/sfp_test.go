package collector

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestCollectSFPFromResultSkipsEmptyInventory(t *testing.T) {
	result := map[string]interface{}{
		"interfaces": map[string]interface{}{
			"Ethernet2": map[string]interface{}{},
		},
	}

	ch := make(chan prometheus.Metric, 10)
	if err := collectSFPFromResult(result, ch); err != nil {
		t.Fatalf("collectSFPFromResult failed: %v", err)
	}
	close(ch)

	assertMetrics(t, collectAll(ch), []string{
		renderMetricStr("eos_sfp_narrow_band", map[string]string{"interface": "Ethernet2"}, 0),
	})
}

func TestCollectSFPFromResultFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/sfp_show_interfaces_transceiver_detail.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	ch := make(chan prometheus.Metric, 2000)
	if err := collectSFPFromResult(result, ch); err != nil {
		t.Fatalf("collectSFPFromResult failed: %v", err)
	}
	close(ch)

	var want []string

	interfaces, ok := result["interfaces"].(map[string]interface{})
	if !ok {
		t.Fatalf("fixture missing interfaces")
	}
	for name, entry := range interfaces {
		iface, ok := entry.(map[string]interface{})
		if !ok {
			continue
		}

		lbl := map[string]string{"interface": name}
		narrowBand := boolToFloat(toBool(iface["narrowBand"]))
		want = append(want, renderMetricStr("eos_sfp_narrow_band", lbl, narrowBand))

		serial := extractSFPString(iface, []string{
			"serialNumber", "serial", "serialNum", "vendorSn", "vendorSerialNumber",
		})
		mediaType := extractSFPString(iface, []string{
			"mediaType", "media", "transceiverType", "type",
		})
		if mediaType != "" || serial != "" {
			want = append(want, renderMetricStr("eos_sfp_media_info", map[string]string{
				"interface": name, "media_type": fallbackLabel(mediaType), "serial": fallbackLabel(serial),
			}, 1))
		}

		if updateTime, _ := toFloat64(iface["updateTime"]); updateTime > 0 {
			want = append(want, renderMetricStr("eos_sfp_update_timestamp_seconds", lbl, updateTime))
		}

		if val, ok := extractSensorValue(iface, "temperature"); ok {
			want = append(want, renderMetricStr("eos_sfp_temperature_celsius", lbl, val))
		} else if val, ok := extractSensorValue(iface, "moduleTemperature"); ok {
			want = append(want, renderMetricStr("eos_sfp_temperature_celsius", lbl, val))
		}
		if val, ok := extractSensorValue(iface, "voltage"); ok {
			want = append(want, renderMetricStr("eos_sfp_voltage_volts", lbl, val))
		} else if val, ok := extractSensorValue(iface, "supplyVoltage"); ok {
			want = append(want, renderMetricStr("eos_sfp_voltage_volts", lbl, val))
		}
		if val, ok := extractSensorValue(iface, "txBias"); ok {
			want = append(want, renderMetricStr("eos_sfp_tx_bias_ma", lbl, val))
		} else if val, ok := extractSensorValue(iface, "txBiasCurrent"); ok {
			want = append(want, renderMetricStr("eos_sfp_tx_bias_ma", lbl, val))
		}
		if val, ok := extractSensorValue(iface, "txPower"); ok {
			want = append(want, renderMetricStr("eos_sfp_tx_power_dbm", lbl, val))
		} else if val, ok := extractSensorValue(iface, "txOpticalPower"); ok {
			want = append(want, renderMetricStr("eos_sfp_tx_power_dbm", lbl, val))
		}
		if val, ok := extractSensorValue(iface, "rxPower"); ok {
			want = append(want, renderMetricStr("eos_sfp_rx_power_dbm", lbl, val))
		} else if val, ok := extractSensorValue(iface, "rxOpticalPower"); ok {
			want = append(want, renderMetricStr("eos_sfp_rx_power_dbm", lbl, val))
		}
	}

	assertMetrics(t, collectAll(ch), want)
}
