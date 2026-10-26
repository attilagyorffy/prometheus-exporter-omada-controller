package collector

import (
	"github.com/attilagyorffy/prometheus-exporter-omada-controller/omada"
	"math"
	"testing"
)

func TestProbeParsing(t *testing.T) {
	targets := map[string][]*omada.ConnectedClient{"10.0.0.1": {{}}, "10.0.0.2": {{}}, "10.0.0.3": {{}}}
	results := parseProbes("10.0.0.1 : 1.0 - 3.0\n10.0.0.2 : - - -\n10.0.0.3 : permission denied\n10.0.0.4 : 1 2 3", targets)
	if len(results) != 2 || results["10.0.0.1"].replies != 2 || math.Abs(results["10.0.0.1"].rtt-.002) > 1e-9 {
		t.Fatalf("unexpected results: %+v", results)
	}
	if results["10.0.0.2"].replies != 0 {
		t.Fatal("all lost must have zero replies")
	}
	for _, bad := range []string{"NaN 1 2", "-1 1 2", "+Inf 1 2", "1 2"} {
		if len(parseProbes("10.0.0.1 : "+bad, targets)) != 0 {
			t.Fatalf("accepted %q", bad)
		}
	}
}
