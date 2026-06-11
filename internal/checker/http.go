package checker

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// HTTPChecker performs HTTP/HTTPS health checks.
type HTTPChecker struct {
	Client   *http.Client
	Method   string
	Timeout  time.Duration
	Expected []int // acceptable status codes (default: 2xx)
}

// NewHTTPChecker returns a default HTTPChecker.
func NewHTTPChecker() *HTTPChecker {
	return &HTTPChecker{
		Method:  http.MethodGet,
		Timeout: 10 * time.Second,
		Client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Check performs a single HTTP check against the target URL.
func (h *HTTPChecker) Check(ctx context.Context, target string) Result {
	res := Result{Target: target, CheckedAt: time.Now().UTC()}

	parsed, err := url.Parse(target)
	if err != nil {
		res.Status = StatusDown
		res.Error = fmt.Sprintf("invalid url: %v", err)
		return res
	}
	if parsed.Scheme == "" {
		parsed.Scheme = "http"
		target = parsed.String()
		res.Target = target
	}

	reqCtx, cancel := context.WithTimeout(ctx, h.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, h.Method, target, nil)
	if err != nil {
		res.Status = StatusDown
		res.Error = fmt.Sprintf("request build failed: %v", err)
		return res
	}
	req.Header.Set("User-Agent", "beacon/0.2 (+https://github.com/oguzhankalelioglu/beacon)")

	start := time.Now()
	resp, err := h.Client.Do(req)
	elapsed := time.Since(start)
	res.Duration = elapsed
	res.ResponseMs = elapsed.Milliseconds()

	if err != nil {
		res.Status = StatusDown
		res.Error = err.Error()
		return res
	}
	defer resp.Body.Close()

	res.Code = resp.StatusCode

	if h.isAcceptable(resp.StatusCode) {
		res.Status = StatusUp
	} else {
		res.Status = StatusDown
		res.Error = fmt.Sprintf("unexpected status code: %d", resp.StatusCode)
	}
	return res
}

func (h *HTTPChecker) isAcceptable(code int) bool {
	if len(h.Expected) == 0 {
		return code >= 200 && code < 300
	}
	for _, c := range h.Expected {
		if c == code {
			return true
		}
	}
	return false
}
