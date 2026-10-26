package collector

import (
	"context"
	"log/slog"
	"math"
	"net/netip"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/attilagyorffy/prometheus-exporter-omada-controller/omada"
	"github.com/prometheus/client_golang/prometheus"
)

var probeCollectionDesc = prometheus.NewDesc("omada_probe_collection_success", "Whether the ICMP probe process returned complete results for all eligible clients", []string{"site"}, nil)

var probeDescs = []*prometheus.Desc{
	prometheus.NewDesc("omada_station_probe_success", "Whether at least one of three ICMP echo probes from the exporter received a reply; sleeping clients may ignore ICMP", stationLabels, nil),
	prometheus.NewDesc("omada_station_probe_packet_loss_ratio", "Fraction of three ICMP echo probes from the exporter without replies; not an 802.11 frame loss measurement", stationLabels, nil),
	prometheus.NewDesc("omada_station_probe_rtt_seconds", "Mean round-trip time of received ICMP replies from the exporter in seconds; omitted if no replies", stationLabels, nil),
}
var stationLabels = []string{"station", "name", "ap_address", "ap_name", "ssid", "site"}

type probeResult struct {
	replies int
	rtt     float64
}

// parseProbes accepts only complete fping -C 3 summaries for requested IPs.
// A missing/malformed line is a probe execution error, never 100% packet loss.
func parseProbes(output string, targets map[string][]*omada.ConnectedClient) map[string]probeResult {
	results := make(map[string]probeResult)
	for _, line := range strings.Split(output, "\n") {
		ip, values, ok := strings.Cut(line, " : ")
		ip = strings.TrimSpace(ip)
		if !ok || targets[ip] == nil {
			continue
		}
		fields := strings.Fields(values)
		if len(fields) != 3 {
			continue
		}
		result := probeResult{}
		valid := true
		for _, field := range fields {
			if field == "-" {
				continue
			}
			ms, err := strconv.ParseFloat(field, 64)
			if err != nil || ms < 0 || math.IsNaN(ms) || math.IsInf(ms, 0) {
				valid = false
				break
			}
			result.replies++
			result.rtt += ms / 1000
		}
		if valid {
			if result.replies > 0 {
				result.rtt /= float64(result.replies)
			}
			results[ip] = result
		}
	}
	return results
}

func probeClients(clients []*omada.ConnectedClient, site string, ch chan<- prometheus.Metric) {
	if os.Getenv("OMADA_PROBE_ENABLED") == "false" {
		return
	}
	targets := make(map[string][]*omada.ConnectedClient)
	args := []string{"-C", "3", "-q", "-p", "200", "-t", "500", "-i", "1", "--"}
	for _, client := range clients {
		ip, err := netip.ParseAddr(client.IP)
		if !client.Wireless || err != nil || !ip.Is4() || !ip.IsPrivate() {
			continue
		}
		if targets[client.IP] == nil {
			args = append(args, client.IP)
		}
		targets[client.IP] = append(targets[client.IP], client)
	}
	if len(targets) == 0 {
		return
	}
	success := 0.0
	defer func() { ch <- prometheus.MustNewConstMetric(probeCollectionDesc, prometheus.GaugeValue, success, site) }()
	// All clients are probed together. A hard deadline keeps even a large site
	// within the Prometheus scrape budget; partial output is discarded on timeout.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "fping", args...).CombinedOutput()
	if ctx.Err() != nil {
		slog.Warn("ICMP probe deadline exceeded")
		return
	}
	if err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 {
			slog.Warn("ICMP probe execution failed", "error", err)
			return
		}
	}
	results := parseProbes(string(output), targets)
	if len(results) == len(targets) {
		success = 1
	}
	for ip, clients := range targets {
		result, ok := results[ip]
		if !ok {
			slog.Warn("missing ICMP probe result", "ip", ip)
			continue
		}
		for _, client := range clients {
			labels := []string{fixMAC(client.MAC), client.Name, fixMAC(client.ApMAC), client.ApName, client.SSID, site}
			success := 0.0
			if result.replies > 0 {
				success = 1
			}
			for i, value := range []float64{success, 1 - float64(result.replies)/3} {
				ch <- prometheus.MustNewConstMetric(probeDescs[i], prometheus.GaugeValue, value, labels...)
			}
			if result.replies > 0 {
				ch <- prometheus.MustNewConstMetric(probeDescs[2], prometheus.GaugeValue, result.rtt, labels...)
			}
		}
	}
}
