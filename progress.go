package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

type progressWriter struct {
	dest    io.Writer
	total   int64
	written int64 // updated atomically
}

func (pw *progressWriter) Write(p []byte) (int, error) {
	n, err := pw.dest.Write(p)
	atomic.AddInt64(&pw.written, int64(n))
	return n, err
}

// StartProgress launches a goroutine that prints the progress bar every 100ms.
// Call the returned stop function when the download is done.
func (pw *progressWriter) StartProgress() func() {
	start := time.Now()
	ticker := time.NewTicker(100 * time.Millisecond)
	done := make(chan struct{})

	go func() {
		for {
			select {
			case <-ticker.C:
				pw.print(time.Since(start).Seconds())
			case <-done:
				pw.print(time.Since(start).Seconds()) // final print
				fmt.Println()
				return
			}
		}
	}()

	return func() {
		ticker.Stop()
		close(done)
		time.Sleep(50 * time.Millisecond) // let final print finish
	}
}

func (pw *progressWriter) print(elapsed float64) {
	if elapsed == 0 {
		elapsed = 0.001
	}

	written := atomic.LoadInt64(&pw.written)
	speed := float64(written) / elapsed

	downloaded := formatSize(written)
	total := formatSize(pw.total)
	speedStr := formatSpeed(speed)

	eta := ""
	pct := 0.0
	bar := "[" + strings.Repeat(" ", 50) + "]"

	if pw.total > 0 {
		pct = float64(written) / float64(pw.total) * 100
		filled := int(pct / 2)
		bar = "[" + strings.Repeat("=", filled) + strings.Repeat(" ", 50-filled) + "]"
		if speed > 0 {
			remaining := float64(pw.total-written) / speed
			eta = formatDuration(remaining)
		}
	}

	fmt.Fprintf(os.Stdout, "\r %-12s / %-10s %s %6.2f%% %-14s %-4s",
		downloaded, total, bar, pct, speedStr, eta)
}

func formatSize(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	} else if b < 1024*1024 {
		return fmt.Sprintf("%.2f KiB", float64(b)/1024)
	}
	return fmt.Sprintf("%.2f MiB", float64(b)/(1024*1024))
}

func formatSpeed(bytesPerSec float64) string {
	if bytesPerSec < 1024 {
		return fmt.Sprintf("%.2f B/s", bytesPerSec)
	} else if bytesPerSec < 1024*1024 {
		return fmt.Sprintf("%.2f KiB/s", bytesPerSec/1024)
	}
	return fmt.Sprintf("%.2f MiB/s", bytesPerSec/(1024*1024))
}

func formatDuration(seconds float64) string {
	if seconds < 60 {
		return fmt.Sprintf("%.0fs", seconds)
	} else if seconds < 3600 {
		return fmt.Sprintf("%.0fm%.0fs", seconds/60, float64(int(seconds)%60))
	}
	return fmt.Sprintf("%.0fh%.0fm", seconds/3600, float64(int(seconds/60)%60))
}
