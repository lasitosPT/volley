package volley

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// FormatSummary renders a Summary as a human-readable report.
func FormatSummary(s Summary) string {
	var b strings.Builder

	fmt.Fprintf(&b, "Requests   : %d (%d ok, %d failed, %d errored)\n",
		s.Total, s.Success, s.Failed, s.Errored)
	fmt.Fprintf(&b, "Duration   : %s\n", s.Elapsed.Round(time.Millisecond))
	fmt.Fprintf(&b, "Throughput : %.1f req/s\n", s.RequestsPerSecond)
	fmt.Fprintln(&b, "Latency    :")
	fmt.Fprintf(&b, "  min %s  mean %s  max %s\n",
		dur(s.Latency.Min), dur(s.Latency.Mean), dur(s.Latency.Max))
	fmt.Fprintf(&b, "  p50 %s  p90 %s  p95 %s  p99 %s\n",
		dur(s.Latency.P50), dur(s.Latency.P90), dur(s.Latency.P95), dur(s.Latency.P99))

	if len(s.StatusCodes) > 0 {
		codes := make([]int, 0, len(s.StatusCodes))
		for code := range s.StatusCodes {
			codes = append(codes, code)
		}
		sort.Ints(codes)

		fmt.Fprintln(&b, "Status codes:")
		for _, code := range codes {
			fmt.Fprintf(&b, "  %d : %d\n", code, s.StatusCodes[code])
		}
	}

	return b.String()
}

func dur(t time.Duration) string {
	return t.Round(time.Microsecond).String()
}
