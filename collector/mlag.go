package collector

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	Register("mlag", func() Collector { return &mlagCollector{} })
}

type mlagCollector struct{}

func (c *mlagCollector) Name() string     { return "mlag" }
func (c *mlagCollector) Describe() string { return "MLAG status from show mlag" }

var (
	mlagStatusDesc = prometheus.NewDesc("eos_mlag_status",
		"MLAG status (1=active, 0=other)", []string{"state", "neg_status", "config_sanity", "domain_id"}, nil)
	mlagPeerLinkStatusDesc = prometheus.NewDesc("eos_mlag_peer_link_status",
		"MLAG peer link status (1=up, 0=down)", nil, nil)
	mlagPortsActiveFullDesc = prometheus.NewDesc("eos_mlag_ports_active_full",
		"Number of fully active MLAG ports", nil, nil)
	mlagPortsActivePartialDesc = prometheus.NewDesc("eos_mlag_ports_active_partial",
		"Number of partially active MLAG ports", nil, nil)
	mlagPortsInactiveDesc = prometheus.NewDesc("eos_mlag_ports_inactive",
		"Number of inactive MLAG ports", nil, nil)
	mlagPortsDisabledDesc = prometheus.NewDesc("eos_mlag_ports_disabled",
		"Number of disabled MLAG ports", nil, nil)
	mlagConfigSanityDesc = prometheus.NewDesc("eos_mlag_config_sanity",
		"MLAG config sanity (1=consistent, 0=inconsistent)", nil, nil)
)

type showMlag struct {
	State          string             `json:"state"`
	NegStatus      string             `json:"negStatus"`
	ConfigSanity   string             `json:"configSanity"`
	DomainId       string             `json:"domainId"`
	PeerLinkStatus string             `json:"peerLinkStatus"`
	MlagPorts      map[string]float64 `json:"mlagPorts"`
}

func (c *mlagCollector) Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error {
	resp, err := node.RunCommands([]string{"show mlag"}, "json")
	if err != nil {
		return fmt.Errorf("executing show mlag: %w", err)
	}
	if len(resp.Result) == 0 {
		return fmt.Errorf("empty response from show mlag")
	}

	raw, err := json.Marshal(resp.Result[0])
	if err != nil {
		return fmt.Errorf("marshaling mlag result: %w", err)
	}
	var result showMlag
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("unmarshaling mlag: %w", err)
	}

	return collectMlagFromResult(result, ch)
}

func collectMlagFromResult(result showMlag, ch chan<- prometheus.Metric) error {
	statusVal := 0.0
	if result.State == "active" {
		statusVal = 1.0
	}
	ch <- prometheus.MustNewConstMetric(mlagStatusDesc, prometheus.GaugeValue, statusVal,
		result.State, result.NegStatus, result.ConfigSanity, result.DomainId)

	peerLinkVal := 0.0
	if result.PeerLinkStatus == "up" {
		peerLinkVal = 1.0
	}
	ch <- prometheus.MustNewConstMetric(mlagPeerLinkStatusDesc, prometheus.GaugeValue, peerLinkVal)

	sanityVal := 0.0
	if result.ConfigSanity == "consistent" {
		sanityVal = 1.0
	}
	ch <- prometheus.MustNewConstMetric(mlagConfigSanityDesc, prometheus.GaugeValue, sanityVal)

	ch <- prometheus.MustNewConstMetric(mlagPortsActiveFullDesc, prometheus.GaugeValue, result.MlagPorts["Active-full"])
	ch <- prometheus.MustNewConstMetric(mlagPortsActivePartialDesc, prometheus.GaugeValue, result.MlagPorts["Active-partial"])
	ch <- prometheus.MustNewConstMetric(mlagPortsInactiveDesc, prometheus.GaugeValue, result.MlagPorts["Inactive"])
	ch <- prometheus.MustNewConstMetric(mlagPortsDisabledDesc, prometheus.GaugeValue, result.MlagPorts["Disabled"])

	return nil
}
