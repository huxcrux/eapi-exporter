package collector

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestCollectInventoryFromResultFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/inventory_show_inventory.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var result showInventory
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	ch := make(chan prometheus.Metric, 2000)
	if err := collectInventoryFromResult(result, ch); err != nil {
		t.Fatalf("collectInventoryFromResult failed: %v", err)
	}
	close(ch)

	var want []string
	want = append(want, renderMetricStr("eos_inventory_system_info", map[string]string{
		"model":        result.SystemInformation.Name,
		"serial":       result.SystemInformation.SerialNum,
		"hardware_rev": result.SystemInformation.HardwareRev,
	}, 1))

	for slot, psu := range result.PowerSupplySlots {
		want = append(want, renderMetricStr("eos_inventory_power_supply_info", map[string]string{
			"slot":   slot,
			"name":   psu.Name,
			"serial": psu.SerialNum,
		}, 1))
	}

	for slot, fan := range result.FanTraySlots {
		labels := map[string]string{
			"slot":   slot,
			"name":   fan.Name,
			"serial": fan.SerialNum,
		}
		want = append(want, renderMetricStr("eos_inventory_fan_tray_fans_total", labels, float64(fan.NumFans)))
	}

	for slot, xcvr := range result.XcvrSlots {
		if xcvr.MfgName == "Not Present" {
			continue
		}
		if xcvr.MfgName == "" && xcvr.ModelName == "" && xcvr.SerialNum == "" && xcvr.HardwareRev == "" {
			continue
		}
		want = append(want, renderMetricStr("eos_inventory_transceiver_info", map[string]string{
			"slot":         slot,
			"mfg_name":     xcvr.MfgName,
			"model_name":   xcvr.ModelName,
			"serial":       xcvr.SerialNum,
			"hardware_rev": xcvr.HardwareRev,
		}, 1))
	}

	for device, emmc := range result.EmmcFlashDevices {
		want = append(want,
			renderMetricStr("eos_inventory_emmc_info", map[string]string{
				"device": device,
				"model":  emmc.Model,
				"serial": emmc.SerialNum,
			}, 1),
			renderMetricStr("eos_inventory_emmc_storage_size_gib", map[string]string{
				"device": device,
				"model":  emmc.Model,
				"serial": emmc.SerialNum,
				"mount":  emmc.Mount,
			}, emmc.StorageSize),
		)
	}

	assertMetrics(t, collectAll(ch), want)
}
