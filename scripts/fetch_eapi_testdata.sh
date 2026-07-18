#!/usr/bin/env bash

set -euo pipefail

# Update these values for your switch.
EOS_HOST="${EOS_HOST:-localhost}"
EOS_USER="${EOS_USER:-prometheus}"
EOS_PASS="${EOS_PASS:-password}"
EOS_PROTO="${EOS_PROTO:-https}" # https or http
EOS_PORT="${EOS_PORT:-443}"

TESTDATA_DIR="collector/testdata"
BACKUP_DIR="${TESTDATA_DIR}_backup_$(date +%Y%m%d_%H%M%S)"
CMD_CACHE_FILE="${CMD_CACHE_FILE:-scripts/.eapi_command_cache}"

require_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "error: required command not found: $1" >&2
    exit 1
  fi
}

require_cmd curl
require_cmd jq

if [[ ! -d "$TESTDATA_DIR" ]]; then
  mkdir -p "$TESTDATA_DIR"
fi

mkdir -p "$(dirname "$CMD_CACHE_FILE")"
touch "$CMD_CACHE_FILE"

# Backup existing fixtures if any, but do not delete originals up front.
if compgen -G "$TESTDATA_DIR/*.json" >/dev/null; then
  mkdir -p "$BACKUP_DIR"
  cp "$TESTDATA_DIR"/*.json "$BACKUP_DIR"/
  echo "Backed up existing fixtures to: $BACKUP_DIR"
fi

host_for_url="$EOS_HOST"

# URL host must be bracketed for literal IPv6, e.g. https://[2001:db8::1]:443/...
if [[ "$host_for_url" == \[*\] ]]; then
  : # already bracketed
elif [[ "$host_for_url" == *:* ]]; then
  # If a zone index is present (fe80::1%eth0), encode '%' for URLs.
  host_for_url="${host_for_url//%/%25}"
  host_for_url="[$host_for_url]"
fi

api_url="${EOS_PROTO}://${host_for_url}:${EOS_PORT}/command-api"

fetch_to_file() {
  local cmd="$1"
  local out="$2"
  local format="${3:-json}"

  local payload
  payload=$(jq -nc --arg c "$cmd" --arg f "$format" \
    '{jsonrpc:"2.0",method:"runCmds",params:{version:1,format:$f,cmds:[$c]},id:"testdata"}')

  local tmp_resp
  local tmp_out
  tmp_resp=$(mktemp)
  tmp_out=$(mktemp)

  if ! curl -sS -k -u "${EOS_USER}:${EOS_PASS}" \
    "$api_url" \
    -H 'Content-Type: application/json' \
    -d "$payload" > "$tmp_resp"; then
    echo "failed: $cmd (curl error)"
    rm -f "$tmp_resp" "$tmp_out"
    return 1
  fi

  if jq -e '.error != null' "$tmp_resp" >/dev/null 2>&1; then
    echo "failed: $cmd ($(jq -r '.error.message // (.error | tostring)' "$tmp_resp"))"
    rm -f "$tmp_resp" "$tmp_out"
    return 1
  fi

  if ! jq -e '.result[0] != null' "$tmp_resp" >/dev/null 2>&1; then
    echo "failed: $cmd (missing .result[0])"
    rm -f "$tmp_resp" "$tmp_out"
    return 1
  fi

  if ! jq -e '.result[0] | type == "object"' "$tmp_resp" >/dev/null 2>&1; then
    echo "failed: $cmd (.result[0] is not a JSON object)"
    rm -f "$tmp_resp" "$tmp_out"
    return 1
  fi

  jq '.result[0]' "$tmp_resp" > "$tmp_out"
  mv "$tmp_out" "$out"
  rm -f "$tmp_resp"

  echo "wrote $out"
}

failed=()

get_cached_cmd() {
  local key="$1"
  grep -E "^${key}=" "$CMD_CACHE_FILE" | tail -n1 | cut -d'=' -f2-
}

set_cached_cmd() {
  local key="$1"
  local cmd="$2"
  local tmp
  tmp=$(mktemp)
  grep -Ev "^${key}=" "$CMD_CACHE_FILE" > "$tmp" || true
  printf "%s=%s\n" "$key" "$cmd" >> "$tmp"
  mv "$tmp" "$CMD_CACHE_FILE"
}

run_one() {
  local cmd="$1"
  local file="$2"
  local format="${3:-json}"
  if ! fetch_to_file "$cmd" "$file" "$format"; then
    failed+=("$cmd -> $file")
  fi
}

run_one_fallback() {
  local key="$1"
  local file="$2"
  shift 2

  local attempted=()
  local cached
  local cmd

  cached="$(get_cached_cmd "$key")"
  if [[ -n "$cached" ]]; then
    if fetch_to_file "$cached" "$file"; then
      echo "using cached command for $key: $cached"
      return 0
    fi
    echo "cached command failed for $key, retrying candidates..."
  fi

  for cmd in "$@"; do
    if [[ -n "$cached" && "$cmd" == "$cached" ]]; then
      continue
    fi
    attempted+=("$cmd")
    if fetch_to_file "$cmd" "$file"; then
      set_cached_cmd "$key" "$cmd"
      echo "selected command for $key: $cmd"
      return 0
    fi
  done

  failed+=("$(printf "%s (tried: %s) -> %s" "$key" "$(IFS=' | '; echo "${attempted[*]}")" "$file")")
}

run_ntp() {
  local file="$1"
  if fetch_to_file "show ntp status" "$file" "json"; then
    return 0
  fi
  echo "JSON conversion unavailable for NTP; retrying as text..."
  if fetch_to_file "show ntp status" "$file" "text"; then
    return 0
  fi
  failed+=("show ntp status (tried json and text) -> $file")
}

run_one "show ip bgp summary vrf all" "$TESTDATA_DIR/bgp_show_ip_bgp_summary_vrf_all.json"
run_one "show ipv6 bgp summary vrf all" "$TESTDATA_DIR/bgp_show_ipv6_bgp_summary_vrf_all.json"
run_one "show ip ospf neighbor vrf all" "$TESTDATA_DIR/ospf_show_ip_ospf_neighbor_vrf_all.json"
run_one "show ipv6 ospf neighbor vrf all" "$TESTDATA_DIR/ospf_show_ipv6_ospf_neighbor_vrf_all.json"
run_one "show version" "$TESTDATA_DIR/memory_show_version.json"
run_one "show lldp neighbors" "$TESTDATA_DIR/lldp_show_lldp_neighbors.json"
run_one "show interfaces" "$TESTDATA_DIR/interface_show_interfaces.json"
run_one "show inventory" "$TESTDATA_DIR/inventory_show_inventory.json"
run_one "show environment temperature" "$TESTDATA_DIR/temperature_show_environment_temperature.json"
run_one "show interfaces transceiver detail" "$TESTDATA_DIR/sfp_show_interfaces_transceiver_detail.json"
run_one_fallback "route_ipv4" "$TESTDATA_DIR/route_ipv4_show_ip_route_summary_vrf_all.json" "show ip route vrf all summary" "show ip route summary"
run_one_fallback "route_ipv6" "$TESTDATA_DIR/route_ipv6_show_ipv6_route_summary_vrf_all.json" "show ipv6 route vrf all summary" "show ipv6 route summary"
run_one "show hardware capacity" "$TESTDATA_DIR/tcam_show_hardware_capacity.json"
run_one "show reload cause" "$TESTDATA_DIR/reload_show_reload_cause.json"
run_one "show environment power" "$TESTDATA_DIR/power_show_environment_power.json"
run_one_fallback "cooling" "$TESTDATA_DIR/cooling_show_environment_cooling.json" "show system environment cooling" "show environment cooling"
run_one "show mlag" "$TESTDATA_DIR/mlag_show_mlag.json"
run_ntp "$TESTDATA_DIR/ntp_show_ntp_status.json"

echo
echo "Done. Validating JSON files..."
for f in "$TESTDATA_DIR"/*.json; do
  if jq -e 'type == "object"' "$f" >/dev/null 2>&1; then
    echo "ok: $f"
  else
    echo "bad: $f"
  fi
done

if (( ${#failed[@]} > 0 )); then
  echo
  echo "Commands that failed:"
  for item in "${failed[@]}"; do
    echo " - $item"
  done
  exit 1
fi

echo
echo "Active fallback command cache: $CMD_CACHE_FILE"
