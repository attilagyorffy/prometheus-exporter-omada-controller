# Omada Controller Prometheus Exporter

Prometheus exporter for TP-Link Omada Controller WiFi station metrics. Fork of [jamessanford/omada-controller-exporter](https://github.com/jamessanford/omada-controller-exporter) with Omada Controller v6 compatibility.

## Controller v6 Compatibility

The upstream exporter ([jamessanford/omada-controller-exporter](https://github.com/jamessanford/omada-controller-exporter)) targets Controller v5 which uses the site **name** or **key** in API paths. Controller v6 returns API version 3 and requires the site **ID** instead. This fork adds a `SiteID()` method that prefers `id` over `key` over `name`, making the exporter compatible with both Controller v5 and v6.

## Metrics

| Metric | Type | Description |
|--------|------|-------------|
| `omada_station_wireless` | gauge | Is wireless station (1/0) |
| `omada_station_channel` | gauge | Wireless channel |
| `omada_station_wireless_mode` | gauge | Wireless mode |
| `omada_station_signal_rssi` | gauge | Signal strength (dBm) |
| `omada_station_signal_level_pct` | gauge | Signal level (%) |
| `omada_station_powersaving` | gauge | Power-save mode (1/0) |
| `omada_station_transmit_bitrate_mbps` | gauge | Transmit bitrate (Mbps) |
| `omada_station_receive_bitrate_mbps` | gauge | Receive bitrate (Mbps) |
| `omada_station_transmit_bytes_total` | counter | Bytes transmitted |
| `omada_station_receive_bytes_total` | counter | Bytes received |
| `omada_station_transmit_packets_total` | counter | Packets transmitted |
| `omada_station_receive_packets_total` | counter | Packets received |
| `omada_station_last_seen_time_seconds` | counter | Last seen (unix epoch) |
| `omada_station_uptime_seconds` | counter | Station uptime |
| `omada_collector_requests_total` | counter | Total collection requests |
| `omada_collector_errors_total` | counter | Total collection errors |
| `omada_collector_duration_seconds` | gauge | Collection duration |

Labels on station metrics: `station` (MAC), `name`, `ap_address`, `ap_name`, `ssid`, `site`.

## Configuration

| Variable | Default | Required | Description |
|----------|---------|----------|-------------|
| `OMADA_URL` | `https://10.0.0.3:30077` | no | Omada Controller URL |
| `OMADA_USER` | — | yes | Controller username |
| `OMADA_PASS` | — | yes | Controller password |
| `OMADA_INSECURE` | `true` | no | Skip TLS verification |
| `LISTEN_PORT` | `6779` | no | Exporter listen port |
| `LOG_LEVEL` | `info` | no | Log level (debug, info, warn, error) |

The Omada user must have **Admin** role with **All Sites** site privileges.

## Run locally

Requires [1Password CLI](https://developer.1password.com/docs/cli/) for credential injection:

```
make run
```

Then verify:

```
make query
```

## Deploy

```yaml
# Prometheus scrape config
scrape_configs:
  - job_name: omada
    static_configs:
      - targets: ['10.0.0.3:6779']
```

## Tested with

- Omada Controller **v6.1.0.19**
- TP-Link **EAP610** access point

## License

MIT — see [LICENSE](LICENSE). Based on [jamessanford/omada-controller-exporter](https://github.com/jamessanford/omada-controller-exporter).

## Connectivity diagnostics

Validated against Controller 6.3.0.111 / EAP610-Outdoor firmware 1.6.7.

- `omada_station_signal_noise_ratio_db`: optional client `snr`, in dB.
- `omada_station_probe_success`: at least one reply to three ICMP echoes.
- `omada_station_probe_packet_loss_ratio`: unanswered echoes / 3, in [0, 1].
- `omada_station_probe_rtt_seconds`: mean successful ICMP RTT, omitted with no replies.
- `omada_probe_collection_success{site}`: complete probe execution/results; a client
  ignoring ICMP is a valid result, not a process failure.
- `omada_collector_success`: all controller API requests succeeded this scrape;
  partial failures still export available telemetry.
- `omada_ap_radio_{transmit,receive}_{packets_total,retries_total,dropped_packets_total,errors_total}`:
  AP radio counters labeled `ap_address`, `ap_name`, `band`, `site`.

AP counters come from `GET /api/v2/sites/{site}/devices` and
`GET /api/v2/sites/{site}/eaps/{mac}` (`radioTraffic2g`, `radioTraffic5g`,
`radioTraffic5g2`, `radioTraffic6g`). Missing bands/fields are omitted, never
fabricated as zeros. Counters reset when the AP restarts; use Prometheus `rate()`.
Retries are shared AP/radio measurements, not per-client retry counters.

ICMP probes run from the exporter container to active wireless clients with
private IPv4 addresses. All addresses are probed together with `fping` (included
in the image), three echoes per client, 200 ms spacing, 500 ms timeout, and a
3-second process deadline per site. Requires raw ICMP permission (`NET_RAW`,
available in the current root Docker deployment). Set `OMADA_PROBE_ENABLED=false`
to disable. A process failure omits client probe results and sets probe collection
health to zero; it does not fabricate loss values.

ICMP loss measures the full path from the exporter, not 802.11 frame loss.
Sleeping clients, ICMP filtering, or VLAN firewall rules can cause 100% loss even
while Wi-Fi works. RTT includes routing and client power-save delays. There are
no client-offline or ICMP loss alerts because clients are not always on.

Grafana definitions in the parent homelab repo add diagnostic panels and alert on
RSSI below -75 dBm for 10 minutes, exporter unavailability for 5 minutes, controller
collection failure for 5 minutes, and probe process failure for 5 minutes.

Validation: `go test -race ./...` and `go vet ./...`; a candidate container is
scraped against the live controller before promoting the release.
