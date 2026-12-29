package clients

import (
	"math"
	"testing"

	v2 "github.com/komari-monitor/komari/protocol/v2"
)

func TestReportVerifySteal(t *testing.T) {
	if err := ReportVerify(v2.Report{}); err != nil {
		t.Fatalf("legacy or unavailable Steal must be accepted: %v", err)
	}
	for _, value := range []float64{0, 2.5, 100, -1, 100.1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		err := ReportVerify(v2.Report{CPU: v2.CPUReport{Steal: &value}})
		wantValid := !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0 && value <= 100
		if (err == nil) != wantValid {
			t.Errorf("ReportVerify Steal %v = %v, want valid %v", value, err, wantValid)
		}
	}
}
