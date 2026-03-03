package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("inventory", func() Collector { return &inventoryCollector{} })
}

type inventoryCollector struct{}

func (c *inventoryCollector) Name() string { return "inventory" }
func (c *inventoryCollector) Describe() string {
	return "Hardware inventory details from show inventory"
}

var (
	inventorySystemInfoDesc = prometheus.NewDesc("eos_inventory_system_info",
		"System hardware inventory info (always 1)", []string{"model", "serial", "hardware_rev"}, nil)
	inventoryPowerSupplyInfoDesc = prometheus.NewDesc("eos_inventory_power_supply_info",
		"Power supply inventory info (always 1)", []string{"slot", "name", "serial"}, nil)
	inventoryFanTrayCountDesc = prometheus.NewDesc("eos_inventory_fan_tray_fans_total",
		"Number of fans in each fan tray", []string{"slot", "name", "serial"}, nil)
	inventoryXcvrInfoDesc = prometheus.NewDesc("eos_inventory_transceiver_info",
		"Transceiver inventory info (always 1)", []string{"slot", "mfg_name", "model_name", "serial", "hardware_rev"}, nil)
	inventoryEmmcInfoDesc = prometheus.NewDesc("eos_inventory_emmc_info",
		"eMMC flash inventory info (always 1)", []string{"device", "model", "serial"}, nil)
	inventoryEmmcSizeDesc = prometheus.NewDesc("eos_inventory_emmc_storage_size_gib",
		"eMMC flash storage size in GiB", []string{"device", "model", "serial", "mount"}, nil)
)

type showInventory struct {
	SystemInformation inventorySystemInfo         `json:"systemInformation"`
	PowerSupplySlots  map[string]inventoryPSU     `json:"powerSupplySlots"`
	FanTraySlots      map[string]inventoryFanTray `json:"fanTraySlots"`
	XcvrSlots         map[string]inventoryXcvr    `json:"xcvrSlots"`
	EmmcFlashDevices  map[string]inventoryEmmc    `json:"emmcFlashDevices"`
}

type inventorySystemInfo struct {
	Name        string `json:"name"`
	SerialNum   string `json:"serialNum"`
	HardwareRev string `json:"hardwareRev"`
}

type inventoryPSU struct {
	Name      string `json:"name"`
	SerialNum string `json:"serialNum"`
}

type inventoryFanTray struct {
	NumFans   int    `json:"numFans"`
	Name      string `json:"name"`
	SerialNum string `json:"serialNum"`
}

type inventoryXcvr struct {
	MfgName     string `json:"mfgName"`
	ModelName   string `json:"modelName"`
	SerialNum   string `json:"serialNum"`
	HardwareRev string `json:"hardwareRev"`
}

type inventoryEmmc struct {
	Model       string  `json:"model"`
	Mount       string  `json:"mount"`
	SerialNum   string  `json:"serialNum"`
	StorageSize float64 `json:"storageSize"`
}

func (c *inventoryCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show inventory"}, "json")
	if err != nil {
		return fmt.Errorf("executing show inventory: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show inventory")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling inventory result: %w", err)
	}
	var result showInventory
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling inventory: %w", err)
	}

	return collectInventoryFromResult(result, ch)
}

func collectInventoryFromResult(result showInventory, ch chan<- prometheus.Metric) error {
	ch <- prometheus.MustNewConstMetric(
		inventorySystemInfoDesc,
		prometheus.GaugeValue,
		1,
		result.SystemInformation.Name,
		result.SystemInformation.SerialNum,
		result.SystemInformation.HardwareRev,
	)

	for slot, psu := range result.PowerSupplySlots {
		ch <- prometheus.MustNewConstMetric(
			inventoryPowerSupplyInfoDesc,
			prometheus.GaugeValue,
			1,
			slot,
			psu.Name,
			psu.SerialNum,
		)
	}

	for slot, fan := range result.FanTraySlots {
		ch <- prometheus.MustNewConstMetric(
			inventoryFanTrayCountDesc,
			prometheus.GaugeValue,
			float64(fan.NumFans),
			slot,
			fan.Name,
			fan.SerialNum,
		)
	}

	for slot, xcvr := range result.XcvrSlots {
		if strings.EqualFold(strings.TrimSpace(xcvr.MfgName), "not present") {
			continue
		}
		if xcvr.MfgName == "" && xcvr.ModelName == "" && xcvr.SerialNum == "" && xcvr.HardwareRev == "" {
			continue
		}
		ch <- prometheus.MustNewConstMetric(
			inventoryXcvrInfoDesc,
			prometheus.GaugeValue,
			1,
			slot,
			xcvr.MfgName,
			xcvr.ModelName,
			xcvr.SerialNum,
			xcvr.HardwareRev,
		)
	}

	for device, emmc := range result.EmmcFlashDevices {
		ch <- prometheus.MustNewConstMetric(
			inventoryEmmcInfoDesc,
			prometheus.GaugeValue,
			1,
			device,
			emmc.Model,
			emmc.SerialNum,
		)
		ch <- prometheus.MustNewConstMetric(
			inventoryEmmcSizeDesc,
			prometheus.GaugeValue,
			emmc.StorageSize,
			device,
			emmc.Model,
			emmc.SerialNum,
			emmc.Mount,
		)
	}

	return nil
}
