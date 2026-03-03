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
	Register("ntp", func() Collector { return &ntpCollector{} })
}

type ntpCollector struct{}

func (c *ntpCollector) Name() string     { return "ntp" }
func (c *ntpCollector) Describe() string { return "NTP synchronization status from show ntp status" }

var (
	ntpSyncDesc = prometheus.NewDesc("eos_ntp_synchronized",
		"NTP synchronization status (1=synced, 0=unsynced)", nil, nil)
	ntpStratumDesc = prometheus.NewDesc("eos_ntp_stratum",
		"NTP stratum level", nil, nil)
	ntpOffsetDesc = prometheus.NewDesc("eos_ntp_clock_offset_seconds",
		"NTP clock offset in seconds", nil, nil)
	ntpDispersionDesc = prometheus.NewDesc("eos_ntp_root_dispersion_seconds",
		"NTP root dispersion in seconds", nil, nil)
)

type showNTPStatus struct {
	Status         string      `json:"status"`
	Stratum        ntpFloat64  `json:"stratum"`
	ClockOffset    ntpFloat64  `json:"clockOffset"`
	RootDispersion ntpFloat64  `json:"rootDispersion"`
}

// ntpFloat64 accepts EOS values that may be number, string, or null.
type ntpFloat64 float64

func (n *ntpFloat64) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		*n = 0
		return nil
	}

	var any interface{}
	if err := json.Unmarshal(b, &any); err != nil {
		return err
	}

	v, err := toFloat64(any)
	if err != nil {
		return err
	}
	*n = ntpFloat64(v)
	return nil
}

func (c *ntpCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show ntp status"}, "json")
	if err != nil {
		return fmt.Errorf("executing show ntp status: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show ntp status")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling ntp status result: %w", err)
	}
	var result showNTPStatus
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling ntp status: %w", err)
	}

	return collectNTPFromResult(result, ch)
}

func collectNTPFromResult(result showNTPStatus, ch chan<- prometheus.Metric) error {
	syncVal := 0.0
	if strings.EqualFold(result.Status, "synchronised") || strings.EqualFold(result.Status, "synchronized") {
		syncVal = 1.0
	}
	ch <- prometheus.MustNewConstMetric(ntpSyncDesc, prometheus.GaugeValue, syncVal)
	ch <- prometheus.MustNewConstMetric(ntpStratumDesc, prometheus.GaugeValue, float64(result.Stratum))
	ch <- prometheus.MustNewConstMetric(ntpOffsetDesc, prometheus.GaugeValue, float64(result.ClockOffset))
	ch <- prometheus.MustNewConstMetric(ntpDispersionDesc, prometheus.GaugeValue, float64(result.RootDispersion))
	return nil
}
