package collector

import (
	"encoding/json"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

// bgpASN handles ASN values EOS returns as either a JSON number or a JSON string.
type bgpASN string

func (a *bgpASN) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if len(s) > 0 && s[0] == '"' {
		var str string
		if err := json.Unmarshal(b, &str); err != nil {
			return err
		}
		*a = bgpASN(str)
		return nil
	}
	*a = bgpASN(s)
	return nil
}

var (
	bgpPeerStateDesc = prometheus.NewDesc("eos_bgp_peer_state",
		"BGP peer state (1=Established, 0=other)", []string{"vrf", "peer", "asn", "subscription", "state"}, nil)
	bgpPrefixAcceptedDesc = prometheus.NewDesc("eos_bgp_peer_prefixes_accepted",
		"Number of accepted prefixes from BGP peer", []string{"vrf", "peer", "asn", "subscription"}, nil)
	bgpPrefixReceivedDesc = prometheus.NewDesc("eos_bgp_peer_prefixes_received",
		"Number of received prefixes from BGP peer", []string{"vrf", "peer", "asn", "subscription"}, nil)
	bgpMsgSentDesc = prometheus.NewDesc("eos_bgp_peer_messages_sent_total",
		"Total BGP messages sent to peer", []string{"vrf", "peer", "asn", "subscription"}, nil)
	bgpMsgReceivedDesc = prometheus.NewDesc("eos_bgp_peer_messages_received_total",
		"Total BGP messages received from peer", []string{"vrf", "peer", "asn", "subscription"}, nil)
	bgpUptimeDesc = prometheus.NewDesc("eos_bgp_peer_uptime_seconds",
		"BGP peer uptime in seconds", []string{"vrf", "peer", "asn", "subscription"}, nil)
)

type showIPBGPSummary struct {
	VRFs map[string]bgpVRF `json:"vrfs"`
}

type bgpVRF struct {
	Peers map[string]bgpPeer `json:"peers"`
}

type bgpPeer struct {
	PeerState      string  `json:"peerState"`
	Description    string  `json:"description"`
	PrefixAccepted int     `json:"prefixAccepted"`
	PrefixReceived int     `json:"prefixReceived"`
	MsgSent        int     `json:"msgSent"`
	MsgReceived    int     `json:"msgReceived"`
	UpDownTime     float64 `json:"upDownTime"`
	ASN            bgpASN  `json:"asn"`
}

func collectBGPFromResult(result showIPBGPSummary, ch chan<- prometheus.Metric) error {
	for vrfName, vrf := range result.VRFs {
		for peerAddr, peer := range vrf.Peers {
			asn := string(peer.ASN)
			subscription := peer.Description
			stateVal := 0.0
			if peer.PeerState == "Established" {
				stateVal = 1.0
			}

			ch <- prometheus.MustNewConstMetric(bgpPeerStateDesc, prometheus.GaugeValue, stateVal,
				vrfName, peerAddr, asn, subscription, peer.PeerState)
			ch <- prometheus.MustNewConstMetric(bgpPrefixAcceptedDesc, prometheus.GaugeValue,
				float64(peer.PrefixAccepted), vrfName, peerAddr, asn, subscription)
			ch <- prometheus.MustNewConstMetric(bgpPrefixReceivedDesc, prometheus.GaugeValue,
				float64(peer.PrefixReceived), vrfName, peerAddr, asn, subscription)
			ch <- prometheus.MustNewConstMetric(bgpMsgSentDesc, prometheus.CounterValue,
				float64(peer.MsgSent), vrfName, peerAddr, asn, subscription)
			ch <- prometheus.MustNewConstMetric(bgpMsgReceivedDesc, prometheus.CounterValue,
				float64(peer.MsgReceived), vrfName, peerAddr, asn, subscription)
			ch <- prometheus.MustNewConstMetric(bgpUptimeDesc, prometheus.GaugeValue,
				peer.UpDownTime, vrfName, peerAddr, asn, subscription)
		}
	}

	return nil
}
