// Command volley is a concurrent HTTP load tester.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/lasitosPT/volley"
)

const version = "0.1.0"

// headerFlag collects repeatable "-H Name: Value" flags.
type headerFlag map[string]string

func (h headerFlag) String() string { return "" }

func (h headerFlag) Set(v string) error {
	i := strings.IndexByte(v, ':')
	if i < 0 {
		return fmt.Errorf("invalid header %q (expected 'Name: Value')", v)
	}
	h[strings.TrimSpace(v[:i])] = strings.TrimSpace(v[i+1:])
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "volley:", err)
		os.Exit(1)
	}
}

func run() error {
	requests := flag.Int("n", 0, "total number of requests (0 = use -d)")
	concurrency := flag.Int("c", 10, "number of concurrent workers")
	duration := flag.Duration("d", 0, "run for this long instead of a fixed count (e.g. 10s)")
	timeout := flag.Duration("t", 10*time.Second, "per-request timeout")
	method := flag.String("X", "GET", "HTTP method")
	body := flag.String("b", "", "request body")
	showVersion := flag.Bool("version", false, "print version and exit")

	headers := headerFlag{}
	flag.Var(headers, "H", "request header 'Name: Value' (repeatable)")
	flag.Usage = usage
	flag.Parse()

	if *showVersion {
		fmt.Println("volley", version)
		return nil
	}

	url := flag.Arg(0)
	if url == "" {
		flag.Usage()
		return fmt.Errorf("missing URL")
	}
	if *requests == 0 && *duration == 0 {
		*requests = 100
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if *requests > 0 {
		fmt.Fprintf(os.Stderr, "Sending %d requests to %s (concurrency %d)...\n",
			*requests, url, *concurrency)
	} else {
		fmt.Fprintf(os.Stderr, "Load testing %s for %s (concurrency %d)...\n",
			url, *duration, *concurrency)
	}

	summary, err := volley.Run(ctx, volley.Options{
		URL:         url,
		Method:      *method,
		Requests:    *requests,
		Duration:    *duration,
		Concurrency: *concurrency,
		Timeout:     *timeout,
		Headers:     headers,
		Body:        []byte(*body),
	})
	if err != nil {
		return err
	}

	fmt.Print(volley.FormatSummary(summary))
	return nil
}

func usage() {
	fmt.Fprint(os.Stderr, "volley — concurrent HTTP load tester\n\n"+
		"Usage:\n  volley [options] <url>\n\nOptions:\n")
	flag.PrintDefaults()
	fmt.Fprint(os.Stderr, "\nExamples:\n"+
		"  volley -n 1000 -c 50 https://example.com\n"+
		"  volley -d 10s -c 20 https://example.com\n")
}
