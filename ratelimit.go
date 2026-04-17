package main

import (
	"fmt"
	"io"
	"strings"
	"time"
)

type rateLimitedReader struct {
	reader    io.Reader
	rateLimit float64 // bytes per second
	read      int64
	startTime time.Time
}

func (r *rateLimitedReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.read += int64(n)

	elapsed := time.Since(r.startTime).Seconds()
	if elapsed > 0 {
		expectedTime := float64(r.read) / r.rateLimit
		if expectedTime > elapsed {
			time.Sleep(time.Duration((expectedTime - elapsed) * float64(time.Second)))
		}
	}

	return n, err
}

// parseRateLimit converts "400k" or "2M" into bytes per second
func parseRateLimit(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "k") {
		val := 0.0
		fmt.Sscanf(s[:len(s)-1], "%f", &val)
		return val * 1024, nil
	} else if strings.HasSuffix(s, "M") {
		val := 0.0
		fmt.Sscanf(s[:len(s)-1], "%f", &val)
		return val * 1024 * 1024, nil
	}
	val := 0.0
	fmt.Sscanf(s, "%f", &val)
	return val, nil
}
