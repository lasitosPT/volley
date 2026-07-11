// Package volley runs concurrent HTTP load tests and reports latency statistics.
package volley

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Options configures a load test.
type Options struct {
	URL         string
	Method      string            // defaults to GET
	Requests    int               // total requests; if 0, Duration is used instead
	Duration    time.Duration     // run for this long when Requests == 0
	Concurrency int               // number of concurrent workers (defaults to 1)
	Timeout     time.Duration     // per-request timeout
	Headers     map[string]string // request headers
	Body        []byte            // request body
}

// Result is the outcome of a single request.
type Result struct {
	Latency    time.Duration
	StatusCode int // 0 on a transport-level error
	Err        error
}

// Summary aggregates the results of a load test.
type Summary struct {
	Total             int
	Success           int // 2xx and 3xx responses
	Failed            int // 4xx and 5xx responses
	Errored           int // transport-level errors
	Elapsed           time.Duration
	RequestsPerSecond float64
	Latency           LatencyStats
	StatusCodes       map[int]int
}

func (o Options) method() string {
	if o.Method == "" {
		return http.MethodGet
	}
	return o.Method
}

// Run executes the load test described by opts and returns a Summary. It stops
// early if ctx is cancelled (e.g. on Ctrl-C).
func Run(ctx context.Context, opts Options) (Summary, error) {
	if opts.Concurrency < 1 {
		opts.Concurrency = 1
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = opts.Concurrency * 2
	transport.MaxIdleConnsPerHost = opts.Concurrency * 2
	client := &http.Client{Timeout: opts.Timeout, Transport: transport}

	countBased := opts.Requests > 0
	remaining := int64(opts.Requests)

	runCtx := ctx
	if !countBased && opts.Duration > 0 {
		var cancel context.CancelFunc
		runCtx, cancel = context.WithTimeout(ctx, opts.Duration)
		defer cancel()
	}

	results := make([]Result, 0, opts.Requests)
	var mu sync.Mutex
	var wg sync.WaitGroup

	start := time.Now()
	for i := 0; i < opts.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				if countBased && atomic.AddInt64(&remaining, -1) < 0 {
					return
				}
				select {
				case <-runCtx.Done():
					return
				default:
				}
				res := doRequest(runCtx, client, opts)
				mu.Lock()
				results = append(results, res)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	return summarize(results, time.Since(start)), nil
}

func doRequest(ctx context.Context, client *http.Client, opts Options) Result {
	var body io.Reader
	if len(opts.Body) > 0 {
		body = bytes.NewReader(opts.Body)
	}

	req, err := http.NewRequestWithContext(ctx, opts.method(), opts.URL, body)
	if err != nil {
		return Result{Err: err}
	}
	for name, value := range opts.Headers {
		req.Header.Set(name, value)
	}

	started := time.Now()
	resp, err := client.Do(req)
	latency := time.Since(started)
	if err != nil {
		return Result{Latency: latency, Err: err}
	}

	// Drain and close the body so the connection can be reused.
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	return Result{Latency: latency, StatusCode: resp.StatusCode}
}

func summarize(results []Result, elapsed time.Duration) Summary {
	summary := Summary{Total: len(results), Elapsed: elapsed, StatusCodes: map[int]int{}}
	latencies := make([]time.Duration, 0, len(results))

	for _, r := range results {
		if r.Err != nil {
			summary.Errored++
			continue
		}
		latencies = append(latencies, r.Latency)
		summary.StatusCodes[r.StatusCode]++
		if r.StatusCode >= 200 && r.StatusCode < 400 {
			summary.Success++
		} else {
			summary.Failed++
		}
	}

	if elapsed > 0 {
		summary.RequestsPerSecond = float64(summary.Total) / elapsed.Seconds()
	}
	summary.Latency = computeLatency(latencies)
	return summary
}
