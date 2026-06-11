// Package discovery implements a simple TCP port scanner used by
// `beacon discover`. It does parallel TCP connect scans and optional
// banner grabbing on the first kilobyte of the response.
package discovery

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// CommonPorts is a curated set of services worth checking first.
var CommonPorts = []int{
	21, 22, 23, 25, 53, 80, 110, 111, 135, 139, 143, 443, 445, 465,
	587, 631, 873, 993, 995, 1080, 1433, 1521, 1883, 2049, 2375, 2376,
	3000, 3306, 3389, 4369, 5000, 5432, 5601, 5672, 5900, 5984, 6379,
	6443, 7000, 7474, 8000, 8001, 8008, 8080, 8081, 8443, 8888, 9000,
	9042, 9090, 9092, 9200, 9418, 11211, 15672, 27017, 28017, 50000,
}

// Result is a single open port and its banner (if any).
type Result struct {
	Host      string `json:"host"`
	Port      int    `json:"port"`
	Banner    string `json:"banner,omitempty"`
	Latency   time.Duration `json:"-"`
	LatencyMs int64  `json:"latency_ms"`
}

// Scan performs a parallel TCP connect scan of the given host across
// the provided port list and returns the results synchronously.
// If ports is empty, CommonPorts is used.
func Scan(ctx context.Context, host string, ports []int, timeout time.Duration, workers int) []Result {
	if workers <= 0 {
		workers = 50
	}
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	if len(ports) == 0 {
		ports = CommonPorts
	}
	if workers > len(ports) {
		workers = len(ports)
	}

	type job struct {
		port int
	}
	type outcome struct {
		res Result
		ok  bool
	}

	jobs := make(chan job)
	out := make(chan outcome, len(ports)) // buffered: every probe gets a slot

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
				}
				r, ok := probe(ctx, host, j.port, timeout)
				out <- outcome{r, ok}
			}
		}()
	}

	// Feed jobs.
	go func() {
		defer close(jobs)
		for _, p := range ports {
			j := job{port: p}
			select {
			case <-ctx.Done():
				return
			case jobs <- j:
			}
		}
	}()

	// Collect outcomes.
	go func() {
		wg.Wait()
		close(out)
	}()

	var results []Result
	for o := range out {
		if o.ok {
			results = append(results, o.res)
		}
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Port < results[j].Port })
	return results
}

func probe(ctx context.Context, host string, port int, timeout time.Duration) (Result, bool) {
	d := net.Dialer{Timeout: timeout}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	start := time.Now()
	// Force IPv4 first, then fall back to dual-stack.
	network := "tcp4"
	conn, err := d.DialContext(ctx, network, addr)
	if err != nil {
		network = "tcp"
		conn, err = d.DialContext(ctx, network, addr)
		if err != nil {
			return Result{}, false
		}
	}
	elapsed := time.Since(start)
	r := Result{Host: host, Port: port, Latency: elapsed, LatencyMs: elapsed.Milliseconds()}

	// Best-effort banner grab: read up to 1KB then close.
	_ = conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	buf := make([]byte, 1024)
	n, _ := conn.Read(buf)
	_ = conn.Close()
	if n > 0 {
		banner := strings.TrimSpace(string(buf[:n]))
		banner = strings.Map(func(r rune) rune {
			if r < 32 && r != '\t' {
				return -1
			}
			return r
		}, banner)
		if banner != "" {
			r.Banner = banner
		}
	}
	return r, true
}

// Format produces a one-line, human-friendly representation of a result.
func (r Result) Format() string {
	if r.Banner != "" {
		return fmt.Sprintf("%s:%d  open  %dms  %s",
			r.Host, r.Port, r.LatencyMs, truncate(r.Banner, 80))
	}
	return fmt.Sprintf("%s:%d  open  %dms", r.Host, r.Port, r.LatencyMs)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
