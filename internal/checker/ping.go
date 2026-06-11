package checker

import (
	"bytes"
	"context"
	"os/exec"
	"runtime"
	"strconv"
	"time"
)

// runPing shells out to the platform ping binary. Returns the trimmed
// stdout/stderr output and the error from the command.
func runPing(ctx context.Context, target string, timeoutSec int) ([]byte, error) {
	var args []string
	switch runtime.GOOS {
	case "windows":
		args = []string{"-n", "1", "-w", strconv.Itoa(timeoutSec * 1000), target}
	case "darwin":
		args = []string{"-c", "1", "-W", strconv.Itoa(timeoutSec*1000), target}
	default: // linux, freebsd, etc.
		args = []string{"-c", "1", "-W", strconv.Itoa(timeoutSec), target}
	}

	c, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec+1)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, "ping", args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return bytes.TrimSpace(buf.Bytes()), err
}
