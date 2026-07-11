package volley

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunCountBased(t *testing.T) {
	var hits int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&hits, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	s, err := Run(context.Background(), Options{
		URL: srv.URL, Requests: 50, Concurrency: 5, Timeout: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if s.Total != 50 {
		t.Errorf("Total = %d, want 50", s.Total)
	}
	if s.Success != 50 {
		t.Errorf("Success = %d, want 50", s.Success)
	}
	if got := atomic.LoadInt64(&hits); got != 50 {
		t.Errorf("server received %d requests, want 50", got)
	}
	if s.StatusCodes[200] != 50 {
		t.Errorf("200 responses = %d, want 50", s.StatusCodes[200])
	}
}

func TestRunCountsFailures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	s, _ := Run(context.Background(), Options{
		URL: srv.URL, Requests: 10, Concurrency: 2, Timeout: time.Second,
	})
	if s.Failed != 10 || s.Success != 0 {
		t.Errorf("expected 10 failed / 0 ok, got %+v", s)
	}
}

func TestRunTransportError(t *testing.T) {
	// Port 1 is not listening → connection refused (a transport error).
	s, _ := Run(context.Background(), Options{
		URL: "http://127.0.0.1:1/", Requests: 3, Concurrency: 1, Timeout: 200 * time.Millisecond,
	})
	if s.Errored != 3 {
		t.Errorf("expected 3 errored, got %+v", s)
	}
}

func TestRunDurationBased(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	s, err := Run(context.Background(), Options{
		URL: srv.URL, Duration: 150 * time.Millisecond, Concurrency: 4, Timeout: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if s.Total == 0 {
		t.Error("expected some requests to be made in duration mode")
	}
}
