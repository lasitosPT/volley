package volley

import (
	"strings"
	"testing"
	"time"
)

func TestFormatSummary(t *testing.T) {
	s := Summary{
		Total:             10,
		Success:           9,
		Failed:            1,
		Elapsed:           2 * time.Second,
		RequestsPerSecond: 5,
		StatusCodes:       map[int]int{200: 9, 500: 1},
		Latency: LatencyStats{
			Min:  time.Millisecond,
			Max:  3 * time.Millisecond,
			Mean: 2 * time.Millisecond,
			P50:  2 * time.Millisecond,
			P90:  3 * time.Millisecond,
			P95:  3 * time.Millisecond,
			P99:  3 * time.Millisecond,
		},
	}

	out := FormatSummary(s)
	for _, want := range []string{"Requests   : 10", "5.0 req/s", "p99", "200 : 9", "500 : 1"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}
