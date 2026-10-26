package collector

import (
	"github.com/prometheus/client_golang/prometheus"
	"log/slog"
)

var radioFields = []struct{ field, name, help string }{
	{"txPkts", "transmit_packets_total", "Packets transmitted by the AP radio since AP startup"},
	{"rxPkts", "receive_packets_total", "Packets received by the AP radio since AP startup"},
	{"txRetryPkts", "transmit_retries_total", "Transmitted packets retried by the AP radio since AP startup"},
	{"rxRetryPkts", "receive_retries_total", "Received retry packets reported by the AP radio since AP startup"},
	{"txDropPkts", "transmit_dropped_packets_total", "Transmitted packets dropped by the AP radio since AP startup"},
	{"rxDropPkts", "receive_dropped_packets_total", "Received packets dropped by the AP radio since AP startup"},
	{"txErrPkts", "transmit_errors_total", "Transmit error packets reported by the AP radio since AP startup"},
	{"rxErrPkts", "receive_errors_total", "Receive error packets reported by the AP radio since AP startup"},
}
var radioDescs = func() []*prometheus.Desc {
	var descs []*prometheus.Desc
	for _, field := range radioFields {
		descs = append(descs, prometheus.NewDesc("omada_ap_radio_"+field.name, field.help, []string{"ap_address", "ap_name", "band", "site"}, nil))
	}
	return descs
}()

func (c *Collector) collectRadios(siteID, siteName string, ch chan<- prometheus.Metric) bool {
	aps, err := c.controller.AccessPoints(siteID)
	if err != nil {
		slog.Error("failed to get access points", "error", err)
		return false
	}
	success := true
	for _, device := range aps {
		ap, err := c.controller.RadioTraffic(siteID, device.MAC)
		if err != nil {
			slog.Error("failed to get radio traffic", "ap", device.MAC, "error", err)
			success = false
			continue
		}
		for band, fields := range map[string]map[string]float64{"2.4GHz": ap.Radio2G, "5GHz": ap.Radio5G, "5GHz-2": ap.Radio5G2, "6GHz": ap.Radio6G} {
			for i, field := range radioFields {
				if value, ok := fields[field.field]; ok {
					ch <- prometheus.MustNewConstMetric(radioDescs[i], prometheus.CounterValue, value, fixMAC(device.MAC), device.Name, band, siteName)
				}
			}
		}
	}
	return success
}
