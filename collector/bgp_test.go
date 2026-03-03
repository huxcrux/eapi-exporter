package collector

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestCollectBGPFromResultEmpty(t *testing.T) {
	result := showIPBGPSummary{VRFs: map[string]bgpVRF{}}

	ch := make(chan prometheus.Metric, 10)
	if err := collectBGPFromResult(result, ch); err != nil {
		t.Fatalf("collectBGPFromResult failed: %v", err)
	}
	close(ch)

	assertMetrics(t, collectAll(ch), nil)
}

func TestCollectBGPFromResultFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/bgp_show_ip_bgp_summary_vrf_all.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var result showIPBGPSummary
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	ch := make(chan prometheus.Metric, 200)
	if err := collectBGPFromResult(result, ch); err != nil {
		t.Fatalf("collectBGPFromResult failed: %v", err)
	}
	close(ch)

	var want []string
	for vrfName, vrf := range result.VRFs {
		for peerAddr, peer := range vrf.Peers {
			asn := string(peer.ASN)
			subscription := peer.Description
			stateVal := 0.0
			if peer.PeerState == "Established" {
				stateVal = 1.0
			}
			l4 := map[string]string{"vrf": vrfName, "peer": peerAddr, "asn": asn, "subscription": subscription}
			l5 := map[string]string{"vrf": vrfName, "peer": peerAddr, "asn": asn, "subscription": subscription, "state": peer.PeerState}
			want = append(want,
				renderMetricStr("eos_bgp_peer_state", l5, stateVal),
				renderMetricStr("eos_bgp_peer_prefixes_accepted", l4, float64(peer.PrefixAccepted)),
				renderMetricStr("eos_bgp_peer_prefixes_received", l4, float64(peer.PrefixReceived)),
				renderMetricStr("eos_bgp_peer_messages_sent_total", l4, float64(peer.MsgSent)),
				renderMetricStr("eos_bgp_peer_messages_received_total", l4, float64(peer.MsgReceived)),
				renderMetricStr("eos_bgp_peer_uptime_seconds", l4, peer.UpDownTime),
			)
		}
	}

	assertMetrics(t, collectAll(ch), want)
}
