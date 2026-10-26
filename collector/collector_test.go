package collector

import (
	"github.com/attilagyorffy/prometheus-exporter-omada-controller/omada"
	"github.com/prometheus/client_golang/prometheus"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCollectionTelemetryAndFailure(t *testing.T) {
	t.Setenv("OMADA_PROBE_ENABLED", "false")
	fail := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := `{"errorCode":0,"result":{}}`
		switch {
		case r.URL.Path == "/api/info":
			response = `{"result":{"omadacId":"controller"}}`
		case strings.HasSuffix(r.URL.Path, "/login"):
			response = `{"result":{"token":"token"}}`
		case strings.HasSuffix(r.URL.Path, "/sites"):
			response = `{"result":{"data":[{"id":"site","name":"Home"}]}}`
		case strings.HasSuffix(r.URL.Path, "/devices"):
			response = `{"result":[{"type":"ap","mac":"AA-BB","name":"AP"}]}`
		case strings.Contains(r.URL.Path, "/eaps/"):
			response = `{"result":{"radioTraffic2g":{"txRetryPkts":7,"rxDropPkts":0}}}`
			if fail {
				response = `{"errorCode":-1,"msg":"unavailable"}`
			}
		case strings.HasSuffix(r.URL.Path, "/clients"):
			response = `{"result":{"totalRows":1,"data":[{"mac":"CC-DD","wireless":true,"name":"Client","rssi":-75,"snr":20}]}}`
		}
		w.Write([]byte(response))
	}))
	defer server.Close()
	client, err := omada.NewClient(server.URL, "user", "password", false)
	if err != nil {
		t.Fatal(err)
	}
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(New(client))
	for _, failure := range []bool{false, true} {
		fail = failure
		families, err := registry.Gather()
		if err != nil {
			t.Fatal(err)
		}
		values := map[string]float64{}
		for _, f := range families {
			for _, m := range f.Metric {
				if m.Gauge != nil {
					values[f.GetName()] = m.Gauge.GetValue()
				}
				if m.Counter != nil {
					values[f.GetName()] = m.Counter.GetValue()
				}
			}
		}
		expected := 1.
		if failure {
			expected = 0
		}
		if values["omada_collector_success"] != expected {
			t.Fatalf("health: %+v", values)
		}
		if !failure && values["omada_ap_radio_transmit_retries_total"] != 7 {
			t.Fatalf("missing retries: %+v", values)
		}
		if _, ok := values["omada_ap_radio_receive_retries_total"]; ok {
			t.Fatal("absent fields must not become zero")
		}
		if values["omada_station_signal_noise_ratio_db"] != 20 {
			t.Fatal("missing SNR")
		}
	}
}
