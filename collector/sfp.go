package collector

import (
	"context"
	"fmt"
	"strings"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("sfp", func() Collector { return &sfpCollector{} })
}

type sfpCollector struct{}

func (c *sfpCollector) Name() string { return "sfp" }
func (c *sfpCollector) Describe() string {
	return "Transceiver diagnostics from EOS transceiver commands"
}

var (
	sfpRxPowerDesc = prometheus.NewDesc("eos_sfp_rx_power_dbm",
		"SFP receive power in dBm", []string{"interface"}, nil)
	sfpTxPowerDesc = prometheus.NewDesc("eos_sfp_tx_power_dbm",
		"SFP transmit power in dBm", []string{"interface"}, nil)
	sfpTxBiasDesc = prometheus.NewDesc("eos_sfp_tx_bias_ma",
		"SFP transmit bias current in mA", []string{"interface"}, nil)
	sfpVoltageDesc = prometheus.NewDesc("eos_sfp_voltage_volts",
		"SFP supply voltage in volts", []string{"interface"}, nil)
	sfpTemperatureDesc = prometheus.NewDesc("eos_sfp_temperature_celsius",
		"SFP temperature in celsius", []string{"interface"}, nil)
	sfpMediaInfoDesc = prometheus.NewDesc("eos_sfp_media_info",
		"SFP media/serial info (always 1)", []string{"interface", "media_type", "serial"}, nil)
	sfpUpdateTimeDesc = prometheus.NewDesc("eos_sfp_update_timestamp_seconds",
		"Last SFP DOM update timestamp (Unix seconds)", []string{"interface"}, nil)
	sfpNarrowBandDesc = prometheus.NewDesc("eos_sfp_narrow_band",
		"Whether SFP reports narrow-band optics (1=true, 0=false)", []string{"interface"}, nil)
)

func (c *sfpCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show interfaces transceiver detail"}, "json")
	if err != nil {
		return fmt.Errorf("executing show interfaces transceiver detail: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show interfaces transceiver detail")
	}

	return collectSFPFromResult(resp.Result[0], ch)
}

func collectSFPFromResult(result map[string]interface{}, ch chan<- prometheus.Metric) error {
	interfaces, ok := result["interfaces"].(map[string]interface{})
	if !ok {
		// Some EOS variants expose interface details under "interfaceStatus".
		interfaces, ok = result["interfaceStatus"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("unexpected format for transceiver data")
		}
	}

	for name, entry := range interfaces {
		iface, ok := entry.(map[string]interface{})
		if !ok {
			continue
		}

		serial := extractSFPString(iface, []string{
			"serialNumber", "serial", "serialNum", "vendorSn", "vendorSerialNumber",
		})
		mediaType := extractSFPString(iface, []string{
			"mediaType", "media", "transceiverType", "type",
		})
		updateTime, _ := toFloat64(iface["updateTime"])
		narrowBand := toBool(iface["narrowBand"])

		if mediaType != "" || serial != "" {
			ch <- prometheus.MustNewConstMetric(
				sfpMediaInfoDesc,
				prometheus.GaugeValue,
				1,
				name,
				fallbackLabel(mediaType),
				fallbackLabel(serial),
			)
		}
		if updateTime > 0 {
			ch <- prometheus.MustNewConstMetric(sfpUpdateTimeDesc, prometheus.GaugeValue, updateTime, name)
		}
		ch <- prometheus.MustNewConstMetric(sfpNarrowBandDesc, prometheus.GaugeValue, boolToFloat(narrowBand), name)

		emitSensorMetric(ch, sfpRxPowerDesc, iface, []string{"rxPower", "rxOpticalPower"}, name)
		emitSensorMetric(ch, sfpTxPowerDesc, iface, []string{"txPower", "txOpticalPower"}, name)
		emitSensorMetric(ch, sfpTxBiasDesc, iface, []string{"txBias", "txBiasCurrent"}, name)
		emitSensorMetric(ch, sfpVoltageDesc, iface, []string{"voltage", "supplyVoltage"}, name)
		emitSensorMetric(ch, sfpTemperatureDesc, iface, []string{"temperature", "moduleTemperature"}, name)
	}

	return nil
}

func emitSensorMetric(ch chan<- prometheus.Metric, desc *prometheus.Desc, iface map[string]interface{}, sensorKeys []string, ifaceName string) {
	for _, sensorKey := range sensorKeys {
		val, ok := extractSensorValue(iface, sensorKey)
		if !ok {
			continue
		}
		ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, val, ifaceName)
		return
	}
}

func extractSensorValue(iface map[string]interface{}, sensorKey string) (float64, bool) {
	var sensorMap map[string]interface{}
	if sd, ok := iface["sensorData"].(map[string]interface{}); ok {
		sensorMap = sd
	} else {
		sensorMap = iface
	}

	// Shape A: {"sensorKey": {"value": 12.3}}
	if sensor, ok := sensorMap[sensorKey].(map[string]interface{}); ok {
		for _, key := range []string{"value", "current", "reading"} {
			if raw, exists := sensor[key]; exists {
				if val, err := toFloat64(raw); err == nil {
					return val, true
				}
			}
		}
	}

	// Shape B: {"sensorKey": 12.3}
	if raw, ok := sensorMap[sensorKey]; ok {
		if val, err := toFloat64(raw); err == nil {
			return val, true
		}
	}

	return 0, false
}

func extractSFPString(iface map[string]interface{}, keys []string) string {
	containers := []map[string]interface{}{iface}
	if idprom, ok := iface["idpromData"].(map[string]interface{}); ok {
		containers = append(containers, idprom)
	}
	if xcvr, ok := iface["transceiverInfo"].(map[string]interface{}); ok {
		containers = append(containers, xcvr)
	}

	for _, container := range containers {
		for _, key := range keys {
			if v, ok := lookupKeyCaseInsensitive(container, key); ok {
				if s := extractStringValue(v); s != "" {
					return s
				}
			}
		}
	}

	return ""
}

func fallbackLabel(v string) string {
	if v == "" {
		return "unknown"
	}
	return v
}

func boolToFloat(v bool) float64 {
	if v {
		return 1
	}
	return 0
}

func toBool(v interface{}) bool {
	switch val := v.(type) {
	case bool:
		return val
	case string:
		return strings.EqualFold(strings.TrimSpace(val), "true")
	default:
		return false
	}
}

func lookupKeyCaseInsensitive(m map[string]interface{}, key string) (interface{}, bool) {
	if v, ok := m[key]; ok {
		return v, true
	}
	for k, v := range m {
		if strings.EqualFold(k, key) {
			return v, true
		}
	}
	return nil, false
}

func extractStringValue(v interface{}) string {
	switch val := v.(type) {
	case string:
		return strings.TrimSpace(val)
	case []byte:
		return strings.TrimSpace(string(val))
	case map[string]interface{}:
		for _, k := range []string{"value", "rawValue", "text", "description", "name"} {
			if nested, ok := lookupKeyCaseInsensitive(val, k); ok {
				if s := extractStringValue(nested); s != "" {
					return s
				}
			}
		}
		return ""
	case []interface{}:
		for _, item := range val {
			if s := extractStringValue(item); s != "" {
				return s
			}
		}
		return ""
	default:
		s := strings.TrimSpace(fmt.Sprintf("%v", v))
		if s == "" || s == "<nil>" {
			return ""
		}
		return s
	}
}
