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
	Register("temperature", func() Collector { return &temperatureCollector{} })
}

type temperatureCollector struct{}

const temperatureCommand = "show environment temperature"

func (c *temperatureCollector) Name() string { return "temperature" }
func (c *temperatureCollector) Describe() string {
	return "Temperature sensors from EOS environment commands"
}

var (
	tempCurrentDesc = prometheus.NewDesc("eos_temperature_celsius",
		"Current temperature in celsius", []string{"sensor", "description"}, nil)
	tempAlertThresholdDesc = prometheus.NewDesc("eos_temperature_alert_threshold_celsius",
		"Overheat alert threshold in celsius", []string{"sensor", "description"}, nil)
	tempCriticalThresholdDesc = prometheus.NewDesc("eos_temperature_critical_threshold_celsius",
		"Critical temperature threshold in celsius", []string{"sensor", "description"}, nil)
	tempAlertDesc = prometheus.NewDesc("eos_temperature_alert",
		"Whether sensor is in alert state (1=alert, 0=ok)", []string{"sensor", "description"}, nil)
	tempSystemStatusDesc = prometheus.NewDesc("eos_temperature_status",
		"Overall system temperature status (1=ok, 0=overheating/critical)", nil, nil)
)

type showTemperature struct {
	SystemStatus string            `json:"systemStatus"`
	TempSensors  temperatureSensors `json:"tempSensors"`
}

type tempSensor struct {
	Description        string  `json:"description"`
	CurrentTemperature float64 `json:"currentTemperature"`
	OverheatThreshold  float64 `json:"overheatThreshold"`
	CriticalThreshold  float64 `json:"criticalThreshold"`
	InAlertState       bool    `json:"inAlertState"`
}

type tempSensorEntry struct {
	Name string `json:"name"`
	tempSensor
}

// temperatureSensors accepts either:
// 1) map[string]tempSensor
// 2) []tempSensorEntry (EOS "show environment temperature")
type temperatureSensors map[string]tempSensor

func (t *temperatureSensors) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		*t = temperatureSensors{}
		return nil
	}

	if strings.HasPrefix(s, "{") {
		var m map[string]tempSensor
		if err := json.Unmarshal(b, &m); err != nil {
			return err
		}
		*t = temperatureSensors(m)
		return nil
	}

	if strings.HasPrefix(s, "[") {
		var arr []tempSensorEntry
		if err := json.Unmarshal(b, &arr); err != nil {
			return err
		}
		m := make(temperatureSensors, len(arr))
		for i, entry := range arr {
			name := strings.TrimSpace(entry.Name)
			if name == "" {
				name = fmt.Sprintf("sensor_%d", i+1)
			}
			m[name] = entry.tempSensor
		}
		*t = m
		return nil
	}

	return fmt.Errorf("unsupported tempSensors JSON shape")
}

func (c *temperatureCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{temperatureCommand}, "json")
	if err != nil {
		return fmt.Errorf("executing show environment temperature: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show environment temperature")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling temperature result: %w", err)
	}
	var result showTemperature
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling temperature: %w", err)
	}

	return collectTemperatureFromResult(result, ch)
}

func collectTemperatureFromResult(result showTemperature, ch chan<- prometheus.Metric) error {
	statusVal := 0.0
	if result.SystemStatus == "temperatureOk" {
		statusVal = 1.0
	}
	ch <- prometheus.MustNewConstMetric(tempSystemStatusDesc, prometheus.GaugeValue, statusVal)

	for name, sensor := range result.TempSensors {
		alertVal := 0.0
		if sensor.InAlertState {
			alertVal = 1.0
		}
		ch <- prometheus.MustNewConstMetric(tempCurrentDesc, prometheus.GaugeValue, sensor.CurrentTemperature, name, sensor.Description)
		ch <- prometheus.MustNewConstMetric(tempAlertThresholdDesc, prometheus.GaugeValue, sensor.OverheatThreshold, name, sensor.Description)
		ch <- prometheus.MustNewConstMetric(tempCriticalThresholdDesc, prometheus.GaugeValue, sensor.CriticalThreshold, name, sensor.Description)
		ch <- prometheus.MustNewConstMetric(tempAlertDesc, prometheus.GaugeValue, alertVal, name, sensor.Description)
	}

	return nil
}
