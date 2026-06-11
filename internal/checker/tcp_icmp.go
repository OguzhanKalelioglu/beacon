package checker

import (
	"context"
	"fmt"
	"net"
	"time"
)

// TCPChecker performs a TCP dial to the target host:port.
type TCPChecker struct {
	Timeout time.Duration
}

// NewTCPChecker returns a default TCPChecker.
func NewTCPChecker() *TCPChecker {
	return &TCPChecker{Timeout: 5 * time.Second}
}

// Check dials the target (host:port) and reports up if the connection succeeds.
func (t *TCPChecker) Check(ctx context.Context, target string) Result {
	res := Result{Target: target, CheckedAt: time.Now().UTC()}

	dialer := &net.Dialer{Timeout: t.Timeout}
	conn, err := dialer.DialContext(ctx, "tcp", target)
	elapsed := time.Since(res.CheckedAt)
	res.Duration = elapsed
	res.ResponseMs = elapsed.Milliseconds()
	if err != nil {
		res.Status = StatusDown
		res.Error = err.Error()
		return res
	}
	_ = conn.Close()
	res.Status = StatusUp
	return res
}

// ICMPChecker performs an ICMP echo (ping) against the target host.
// It shells out to the system `ping` binary so it works in restricted
// environments where raw ICMP sockets are not available.
type ICMPChecker struct {
	Timeout time.Duration
}

// NewICMPChecker returns a default ICMPChecker.
func NewICMPChecker() *ICMPChecker {
	return &ICMPChecker{Timeout: 3 * time.Second}
}

// Check runs `ping -c 1 -W <timeout> <target>` and reports up on success.
func (i *ICMPChecker) Check(ctx context.Context, target string) Result {
	res := Result{Target: target, CheckedAt: time.Now().UTC()}

	host, _, err := net.SplitHostPort(target)
	if err == nil {
		target = host
	}

	// Linux: -c 1 count, -W seconds timeout.
	timeoutSec := int(i.Timeout.Seconds())
	if timeoutSec < 1 {
		timeoutSec = 1
	}

	start := time.Now()
	out, err := runPing(ctx, target, timeoutSec)
	elapsed := time.Since(start)
	res.Duration = elapsed
	res.ResponseMs = elapsed.Milliseconds()
	res.Error = errStr(err, out)
	if err != nil {
		res.Status = StatusDown
		return res
	}
	res.Status = StatusUp
	return res
}

func errStr(err error, out []byte) string {
	if err == nil {
		return ""
	}
	if len(out) == 0 {
		return err.Error()
	}
	return fmt.Sprintf("%s: %s", err.Error(), trim(string(out), 120))
}

func trim(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
