package v2

import (
	"encoding/json"
	"testing"
)

func TestCPUReportStealAvailability(t *testing.T) {
	for _, tc := range []struct {
		input string
		known bool
		want  float64
	}{
		{`{"usage":5}`, false, 0},
		{`{"usage":5,"steal":null}`, false, 0},
		{`{"usage":5,"steal":0}`, true, 0},
		{`{"usage":5,"steal":2.5}`, true, 2.5},
	} {
		var report CPUReport
		if err := json.Unmarshal([]byte(tc.input), &report); err != nil {
			t.Fatal(err)
		}
		if (report.Steal != nil) != tc.known || (report.Steal != nil && *report.Steal != tc.want) {
			t.Fatalf("unexpected Steal availability for %s", tc.input)
		}
		encoded, err := json.Marshal(report)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}
		_, exists := fields["steal"]
		if exists != tc.known {
			t.Fatalf("Steal wire availability changed for %s", tc.input)
		}
	}
}
