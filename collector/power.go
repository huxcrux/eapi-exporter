package collector

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("power", func() Collector { return &powerCollector{} })
}

type powerCollector struct{}

func (c *powerCollector) Name() string     { return "power" }
func (c *powerCollector) Describe() string { return "Power supply status from show environment power" }

var (
	psuStatusDesc = prometheus.NewDesc("eos_power_supply_status",
		"Power supply status (1=ok, 0=other)", []string{"psu", "model", "state"}, nil)
	psuCapacityDesc = prometheus.NewDesc("eos_power_supply_capacity_watts",
		"Power supply capacity in watts", []string{"psu"}, nil)
	psuInputCurrentDesc = prometheus.NewDesc("eos_power_supply_input_current_amps",
		"Power supply input current in amps", []string{"psu"}, nil)
	psuInputVoltageDesc = prometheus.NewDesc("eos_power_supply_input_voltage_volts",
		"Power supply input voltage in volts", []string{"psu"}, nil)
	psuOutputCurrentDesc = prometheus.NewDesc("eos_power_supply_output_current_amps",
		"Power supply output current in amps", []string{"psu"}, nil)
	psuOutputPowerDesc = prometheus.NewDesc("eos_power_supply_output_power_watts",
		"Power supply output power in watts", []string{"psu"}, nil)
	psuTemperatureDesc = prometheus.NewDesc("eos_power_supply_temperature_celsius",
		"Power supply temperature in celsius", []string{"psu"}, nil)
)

type showEnvironmentPower struct {
	PowerSupplies map[string]powerSupply `json:"powerSupplies"`
}

type powerSupply struct {
	State         string  `json:"state"`
	ModelName     string  `json:"modelName"`
	Capacity      float64 `json:"capacity"`
	InputCurrent  float64 `json:"inputCurrent"`
	InputVoltage  float64 `json:"inputVoltage"`
	OutputCurrent float64 `json:"outputCurrent"`
	OutputPower   float64 `json:"outputPower"`
	Temperature   float64 `json:"temperature"`
}

func (c *powerCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show environment power"}, "json")
	if err != nil {
		return fmt.Errorf("executing show environment power: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show environment power")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling environment power result: %w", err)
	}
	var result showEnvironmentPower
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling environment power: %w", err)
	}

	return collectPowerFromResult(result, ch)
}

func collectPowerFromResult(result showEnvironmentPower, ch chan<- prometheus.Metric) error {
	for name, psu := range result.PowerSupplies {
		statusVal := 0.0
		if psu.State == "ok" {
			statusVal = 1.0
		}
		ch <- prometheus.MustNewConstMetric(psuStatusDesc, prometheus.GaugeValue, statusVal, name, psu.ModelName, psu.State)
		ch <- prometheus.MustNewConstMetric(psuCapacityDesc, prometheus.GaugeValue, psu.Capacity, name)
		ch <- prometheus.MustNewConstMetric(psuInputCurrentDesc, prometheus.GaugeValue, psu.InputCurrent, name)
		ch <- prometheus.MustNewConstMetric(psuInputVoltageDesc, prometheus.GaugeValue, psu.InputVoltage, name)
		ch <- prometheus.MustNewConstMetric(psuOutputCurrentDesc, prometheus.GaugeValue, psu.OutputCurrent, name)
		ch <- prometheus.MustNewConstMetric(psuOutputPowerDesc, prometheus.GaugeValue, psu.OutputPower, name)
		ch <- prometheus.MustNewConstMetric(psuTemperatureDesc, prometheus.GaugeValue, psu.Temperature, name)
	}
	return nil
}
