package volley

import (
	"errors"
	"testing"
	"time"
)

func TestPercentile(t *testing.T) {
	sorted := []time.Duration{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	cases := []struct {
		p    int
		want time.Duration
	}{
		{0, 10}, {50, 50}, {90, 90}, {95, 100}, {99, 100}, {100, 100},
	}
	for _, c := range cases {
		if got := percentile(sorted, c.p); got != c.want {
			t.Errorf("percentile(%d) = %v, want %v", c.p, got, c.want)
		}
	}
}

func TestComputeLatency(t *testing.T) {
	got := computeLatency([]time.Duration{30, 10, 20})
	if got.Min != 10 || got.Max != 30 || got.Mean != 20 {
		t.Errorf("unexpected stats: %+v", got)
	}
	if empty := computeLatency(nil); empty.Min != 0 || empty.Max != 0 {
		t.Errorf("empty stats should be zero, got %+v", empty)
	}
}

func TestSummarize(t *testing.T) {
	results := []Result{
		{Latency: 10, StatusCode: 200},
		{Latency: 20, StatusCode: 500},
		{Err: errors.New("boom")},
	}
	s := summarize(results, time.Second)
	if s.Total != 3 || s.Success != 1 || s.Failed != 1 || s.Errored != 1 {
		t.Errorf("unexpected summary: %+v", s)
	}
	if s.StatusCodes[200] != 1 || s.StatusCodes[500] != 1 {
		t.Errorf("unexpected status codes: %v", s.StatusCodes)
	}
	if s.RequestsPerSecond != 3 {
		t.Errorf("RequestsPerSecond = %v, want 3", s.RequestsPerSecond)
	}
}
