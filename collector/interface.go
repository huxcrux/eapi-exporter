package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/aristanetworks/goeapi"
	eapimodule "github.com/aristanetworks/goeapi/module"
	"github.com/prometheus/client_golang/prometheus"
)

type showInterfaces struct {
	Interfaces map[string]switchInterface `json:"interfaces"`
}

type switchInterface struct {
	eapimodule.SwitchInterface
	Duplex string `json:"duplex"`
}

func init() {
	Register("interface", func() Collector { return &interfaceCollector{} })
}

type interfaceCollector struct{}

func (c *interfaceCollector) Name() string { return "interface" }
func (c *interfaceCollector) Describe() string {
	return "Interface statistics from show interfaces"
}

var (
	ifRxBytesDesc = prometheus.NewDesc("eos_interface_rx_bytes_total",
		"Total bytes received on interface", []string{"interface", "description"}, nil)
	ifTxBytesDesc = prometheus.NewDesc("eos_interface_tx_bytes_total",
		"Total bytes transmitted on interface", []string{"interface", "description"}, nil)
	ifRxPktsDesc = prometheus.NewDesc("eos_interface_rx_unicast_packets_total",
		"Total unicast packets received on interface", []string{"interface", "description"}, nil)
	ifTxPktsDesc = prometheus.NewDesc("eos_interface_tx_unicast_packets_total",
		"Total unicast packets transmitted on interface", []string{"interface", "description"}, nil)
	ifRxMcastDesc = prometheus.NewDesc("eos_interface_rx_multicast_packets_total",
		"Total multicast packets received on interface", []string{"interface", "description"}, nil)
	ifTxMcastDesc = prometheus.NewDesc("eos_interface_tx_multicast_packets_total",
		"Total multicast packets transmitted on interface", []string{"interface", "description"}, nil)
	ifRxBcastDesc = prometheus.NewDesc("eos_interface_rx_broadcast_packets_total",
		"Total broadcast packets received on interface", []string{"interface", "description"}, nil)
	ifTxBcastDesc = prometheus.NewDesc("eos_interface_tx_broadcast_packets_total",
		"Total broadcast packets transmitted on interface", []string{"interface", "description"}, nil)
	ifRxErrorsDesc = prometheus.NewDesc("eos_interface_rx_errors_total",
		"Total receive errors on interface", []string{"interface", "description"}, nil)
	ifTxErrorsDesc = prometheus.NewDesc("eos_interface_tx_errors_total",
		"Total transmit errors on interface", []string{"interface", "description"}, nil)
	ifRxDiscardsDesc = prometheus.NewDesc("eos_interface_rx_discards_total",
		"Total receive discards on interface", []string{"interface", "description"}, nil)
	ifTxDiscardsDesc = prometheus.NewDesc("eos_interface_tx_discards_total",
		"Total transmit discards on interface", []string{"interface", "description"}, nil)
	ifLinkStatusChangesDesc = prometheus.NewDesc("eos_interface_link_status_changes_total",
		"Total number of interface link status changes", []string{"interface", "description"}, nil)
	ifBandwidthDesc = prometheus.NewDesc("eos_interface_bandwidth_bps",
		"Interface bandwidth in bits per second", []string{"interface", "description"}, nil)
	ifMTUDesc = prometheus.NewDesc("eos_interface_mtu_bytes",
		"Interface MTU in bytes", []string{"interface", "description"}, nil)
	ifLastStatusChangeDesc = prometheus.NewDesc("eos_interface_last_status_change_timestamp_seconds",
		"Last interface status change Unix timestamp in seconds", []string{"interface", "description"}, nil)
	ifDuplexDesc = prometheus.NewDesc("eos_interface_duplex",
		"Interface duplex mode (always 1)", []string{"interface", "description", "duplex"}, nil)
	ifStatusDesc = prometheus.NewDesc("eos_interface_status",
		"Interface status (1=connected, 0=other)", []string{"interface", "description", "status", "line_protocol"}, nil)
)

func (c *interfaceCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show interfaces"}, "json")
	if err != nil {
		return fmt.Errorf("executing show interfaces: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show interfaces")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling interfaces result: %w", err)
	}
	var result showInterfaces
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling interfaces: %w", err)
	}

	return collectInterfaceFromResult(result, ch)
}

func collectInterfaceFromResult(result showInterfaces, ch chan<- prometheus.Metric) error {
	for name, iface := range result.Interfaces {
		c := iface.InterfaceCounters
		desc := iface.Description

		ch <- prometheus.MustNewConstMetric(ifRxBytesDesc, prometheus.CounterValue, float64(c.InOctets), name, desc)
		ch <- prometheus.MustNewConstMetric(ifTxBytesDesc, prometheus.CounterValue, float64(c.OutOctets), name, desc)
		ch <- prometheus.MustNewConstMetric(ifRxPktsDesc, prometheus.CounterValue, float64(c.InUcastPkts), name, desc)
		ch <- prometheus.MustNewConstMetric(ifTxPktsDesc, prometheus.CounterValue, float64(c.OutUcastPkts), name, desc)
		ch <- prometheus.MustNewConstMetric(ifRxMcastDesc, prometheus.CounterValue, float64(c.InMulticastPkts), name, desc)
		ch <- prometheus.MustNewConstMetric(ifTxMcastDesc, prometheus.CounterValue, float64(c.OutMulticastPkts), name, desc)
		ch <- prometheus.MustNewConstMetric(ifRxBcastDesc, prometheus.CounterValue, float64(c.InBroadcastPkts), name, desc)
		ch <- prometheus.MustNewConstMetric(ifTxBcastDesc, prometheus.CounterValue, float64(c.OutBroadcastPkts), name, desc)
		ch <- prometheus.MustNewConstMetric(ifRxErrorsDesc, prometheus.CounterValue, float64(c.TotalInErrors), name, desc)
		ch <- prometheus.MustNewConstMetric(ifTxErrorsDesc, prometheus.CounterValue, float64(c.TotalOutErrors), name, desc)
		ch <- prometheus.MustNewConstMetric(ifRxDiscardsDesc, prometheus.CounterValue, float64(c.InDiscards), name, desc)
		ch <- prometheus.MustNewConstMetric(ifTxDiscardsDesc, prometheus.CounterValue, float64(c.OutDiscards), name, desc)
		ch <- prometheus.MustNewConstMetric(ifLinkStatusChangesDesc, prometheus.CounterValue, float64(c.LinkStatusChanges), name, desc)
		ch <- prometheus.MustNewConstMetric(ifBandwidthDesc, prometheus.GaugeValue, float64(iface.Bandwidth), name, desc)
		ch <- prometheus.MustNewConstMetric(ifMTUDesc, prometheus.GaugeValue, float64(iface.Mtu), name, desc)
		ch <- prometheus.MustNewConstMetric(ifLastStatusChangeDesc, prometheus.GaugeValue, math.Trunc(iface.LastStatusChangeTimestamp), name, desc)
		ch <- prometheus.MustNewConstMetric(ifDuplexDesc, prometheus.GaugeValue, 1, name, desc, normalizeDuplex(iface.Duplex))

		statusVal := 0.0
		if iface.InterfaceStatus == "connected" {
			statusVal = 1.0
		}
		ch <- prometheus.MustNewConstMetric(ifStatusDesc, prometheus.GaugeValue, statusVal,
			name, desc, iface.InterfaceStatus, iface.LineProtocolStatus)
	}

	return nil
}

func normalizeDuplex(v string) string {
	s := strings.ToLower(strings.TrimSpace(v))
	switch s {
	case "duplexfull", "full":
		return "full"
	case "duplexhalf", "half":
		return "half"
	default:
		if s == "" {
			return "unknown"
		}
		return s
	}
}
