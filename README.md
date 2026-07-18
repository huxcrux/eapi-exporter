# eapi-exporter

A Prometheus exporter for Arista EOS switches using the [eAPI](https://www.arista.com/en/um-eos/eos-section-13-3-using-the-command-api-eapi) interface, written in Go.

Built with [aristanetworks/goeapi](https://github.com/aristanetworks/goeapi) and following the Prometheus [multi-target exporter pattern](https://prometheus.io/docs/guides/multi-target-exporter/).

## Disclaimer

This project is an independent project and is not affiliated with, endorsed by, or sponsored by Arista Networks.

## Features

- Multi-target probing via `/probe?target=...&modules=...`
- Pluggable collector modules (17 modules currently)
- Per-target YAML config with defaults
- Automatic command fallbacks for legacy EOS releases, including EOS 4.18
- Local run, container run, and GHCR release image support

## Quick Start

### 1. Configure EOS eAPI

```text
switch# configure terminal
switch(config)# management api http-commands
switch(config-mgmt-api-http-cmds)# no shutdown
switch(config-mgmt-api-http-cmds)# protocol https
switch(config)# username prometheus privilege 1 role network-operator secret <password>
```

Verify:

```text
switch# show management api http-commands
```

### 2. Configure exporter

Create `config.yaml`:

```yaml
listen: ":9200"

defaults:
  username: prometheus
  password: secretpassword
  transport: https
  port: 443

targets:
  leaf1.example.com: {}
  spine1.example.com:
    transport: http
    port: 80
  leaf2.example.com:
    address: 10.0.0.2
  spine2.example.com:
    address: 2001:db8::1
```

### 3. Run exporter

Run locally:

```bash
make run
```

Run container from source:

```bash
make docker-build
make docker-run
```

Run prebuilt GHCR image directly:

```bash
docker run --rm --name ghcr -p 9200:9200 \
  -v $(pwd)/config.yaml:/etc/eapi-exporter/config.yaml:ro \
  ghcr.io/huxcrux/eapi-exporter:latest
```

### 4. Scrape

```bash
# All modules
curl 'http://localhost:9200/probe?target=leaf1.example.com&modules=all'

# Selected modules
curl 'http://localhost:9200/probe?target=leaf1.example.com&modules=bgp_ipv4,bgp_ipv6,interface,inventory,temperature'

# Exporter internal metrics
curl 'http://localhost:9200/metrics'
```

## Endpoints

- `/` landing page
- `/probe` target probe endpoint
- `/metrics` exporter process metrics

## Global Probe Metrics

Emitted for every probe request:

- `eos_up`
- `eos_scrape_duration_seconds{module="..."}`
- `eos_scrape_success{module="..."}`

## EOS Command Compatibility

The exporter automatically retries known legacy command forms when the preferred command is unavailable. No per-target EOS version setting is required.

| Module | Preferred command | EOS 4.18 fallback |
| --- | --- | --- |
| `temperature` | `show environment temperature` | Same command on all supported releases |
| `cooling` | `show system environment cooling` | `show environment cooling` |
| `route_ipv4` | `show ip route vrf all summary` | `show ip route summary` |
| `route_ipv6` | `show ipv6 route vrf all summary` | `show ipv6 route summary` |
| `ntp` | `show ntp status` as JSON | Same command retried as text |

The legacy route-summary commands report the default VRF only. All-VRF collection remains enabled when EOS supports the preferred commands. Text-mode NTP exposes synchronization and stratum; clock offset and root dispersion are emitted as zero when EOS does not provide structured values.

The `scripts/fetch_eapi_testdata.sh` fixture generator uses the same fallbacks and caches the successful cooling and route commands in `scripts/.eapi_command_cache`.

## Modules, Commands, and Metrics

### `bgp_ipv4`

Command: `show ip bgp summary vrf all`

Metrics:

- `eos_bgp_peer_state`
- `eos_bgp_peer_prefixes_accepted`
- `eos_bgp_peer_prefixes_received`
- `eos_bgp_peer_messages_sent_total`
- `eos_bgp_peer_messages_received_total`
- `eos_bgp_peer_uptime_seconds`

### `bgp_ipv6`

Command: `show ipv6 bgp summary vrf all`

Metrics:

- `eos_bgp_peer_state`
- `eos_bgp_peer_prefixes_accepted`
- `eos_bgp_peer_prefixes_received`
- `eos_bgp_peer_messages_sent_total`
- `eos_bgp_peer_messages_received_total`
- `eos_bgp_peer_uptime_seconds`

### `cooling`

Commands: `show system environment cooling`, then `show environment cooling`

Metrics:

- `eos_fan_status`
- `eos_fan_speed_pct`

### `interface`

Command: `show interfaces`

Metrics:

- `eos_interface_status`
- `eos_interface_bandwidth_bps`
- `eos_interface_mtu_bytes`
- `eos_interface_last_status_change_timestamp_seconds`
- `eos_interface_duplex`
- `eos_interface_rx_bytes_total`
- `eos_interface_tx_bytes_total`
- `eos_interface_rx_unicast_packets_total`
- `eos_interface_tx_unicast_packets_total`
- `eos_interface_rx_multicast_packets_total`
- `eos_interface_tx_multicast_packets_total`
- `eos_interface_rx_broadcast_packets_total`
- `eos_interface_tx_broadcast_packets_total`
- `eos_interface_rx_errors_total`
- `eos_interface_tx_errors_total`
- `eos_interface_rx_discards_total`
- `eos_interface_tx_discards_total`
- `eos_interface_link_status_changes_total`

### `inventory`

Command: `show inventory`

Metrics:

- `eos_inventory_system_info`
- `eos_inventory_power_supply_info`
- `eos_inventory_fan_tray_fans_total`
- `eos_inventory_transceiver_info`
- `eos_inventory_emmc_info`
- `eos_inventory_emmc_storage_size_gib`

### `lldp`

Command: `show lldp neighbors`

Metrics:

- `eos_lldp_neighbor_count`
- `eos_lldp_neighbor_info`

### `memory`

Command: `show version`

Metrics:

- `eos_memory_total_bytes`
- `eos_memory_free_bytes`
- `eos_info`

### `mlag`

Command: `show mlag`

Metrics:

- `eos_mlag_status`
- `eos_mlag_peer_link_status`
- `eos_mlag_ports_active_full`
- `eos_mlag_ports_active_partial`
- `eos_mlag_ports_inactive`
- `eos_mlag_ports_disabled`
- `eos_mlag_config_sanity`

### `ntp`

Command: `show ntp status` (JSON with automatic text fallback)

Metrics:

- `eos_ntp_synchronized`
- `eos_ntp_stratum`
- `eos_ntp_clock_offset_seconds`
- `eos_ntp_root_dispersion_seconds`

### `ospf`

Command: `show ip ospf neighbor vrf all`

Metrics:

- `eos_ospf_neighbor_state`
- `eos_ospf_neighbor_adjacency_count`

### `power`

Command: `show environment power`

Metrics:

- `eos_power_supply_status`
- `eos_power_supply_capacity_watts`
- `eos_power_supply_input_current_amps`
- `eos_power_supply_input_voltage_volts`
- `eos_power_supply_output_current_amps`
- `eos_power_supply_output_power_watts`
- `eos_power_supply_temperature_celsius`

### `reload`

Command: `show reload cause`

Metrics:

- `eos_reload_cause_info`

### `route_ipv4`

Commands: `show ip route vrf all summary`, then `show ip route summary`

Metrics:

- `eos_route_total{af="ipv4"}`
- `eos_route_connected{af="ipv4"}`
- `eos_route_static{af="ipv4"}`
- `eos_route_bgp{af="ipv4"}`
- `eos_route_ospf{af="ipv4"}`

### `route_ipv6`

Commands: `show ipv6 route vrf all summary`, then `show ipv6 route summary`

Metrics:

- `eos_route_total{af="ipv6"}`
- `eos_route_connected{af="ipv6"}`
- `eos_route_static{af="ipv6"}`
- `eos_route_bgp{af="ipv6"}`
- `eos_route_ospf{af="ipv6"}`

### `sfp`

Command: `show interfaces transceiver detail`

Metrics:

- `eos_sfp_rx_power_dbm`
- `eos_sfp_tx_power_dbm`
- `eos_sfp_tx_bias_ma`
- `eos_sfp_voltage_volts`
- `eos_sfp_temperature_celsius`
- `eos_sfp_media_info`
- `eos_sfp_update_timestamp_seconds`
- `eos_sfp_narrow_band`

### `tcam`

Command: `show hardware capacity`

Metrics:

- `eos_tcam_table_used`
- `eos_tcam_table_max`

### `temperature`

Command: `show environment temperature`

Metrics:

- `eos_temperature_celsius`
- `eos_temperature_alert_threshold_celsius`
- `eos_temperature_critical_threshold_celsius`
- `eos_temperature_alert`
- `eos_temperature_status`
