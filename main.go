package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: wget <url>")
		os.Exit(1)
	}

	var outputName string
	var outputDir string
	var rateLimit string
	var background bool
	var noProgress bool
	var url string

	for _, arg := range os.Args[1:] {
		switch {
		case strings.HasPrefix(arg, "-O="):
			outputName = strings.TrimPrefix(arg, "-O=")
		case strings.HasPrefix(arg, "-P="):
			outputDir = strings.TrimPrefix(arg, "-P=")
		case strings.HasPrefix(arg, "--rate-limit="):
			rateLimit = strings.TrimPrefix(arg, "--rate-limit=")
		case arg == "-B":
			background = true
		case arg == "--no-progress":
			noProgress = true
		default:
			url = arg
		}
	}

	if background {
		args := []string{}
		for _, arg := range os.Args[1:] {
			if arg != "-B" {
				args = append(args, arg)
			}
		}
		args = append(args, "--no-progress")

		logFile, err := os.Create("wget-log")
		if err != nil {
			fmt.Println("Error creating wget-log:", err)
			os.Exit(1)
		}

		cmd := exec.Command(os.Args[0], args...)
		cmd.Stdout = logFile
		cmd.Stderr = logFile
		if err := cmd.Start(); err != nil {
			fmt.Println("Error starting background process:", err)
			os.Exit(1)
		}

		fmt.Println(`Output will be written to "wget-log".`)
		return
	}

	if url == "" {
		fmt.Println("Usage: wget <url>")
		os.Exit(1)
	}

	if err := download(url, outputName, outputDir, rateLimit, !noProgress); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

func download(url, outputName, outputDir, rateLimit string, showProgress bool) error {
	fmt.Printf("start at %s\n", time.Now().Format("2006-01-02 15:04:05"))

	fmt.Print("sending request, awaiting response... ")
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	fmt.Printf("status %s\n", resp.Status)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	size := resp.ContentLength
	if size < 0 {
		fmt.Println("content size: unknown")
	} else {
		fmt.Printf("content size: %d [~%.2fMB]\n", size, float64(size)/1e6)
	}

	filename := path.Base(url)
	if outputName != "" {
		filename = outputName
	}

	savePath := "./" + filename
	if outputDir != "" {
		dir := outputDir
		if strings.HasPrefix(dir, "~") {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			dir = home + dir[1:]
		}
		savePath = strings.TrimRight(dir, "/\\") + "/" + filename
	}
	fmt.Printf("saving file to: %s\n", savePath)

	file, err := os.Create(savePath)
	if err != nil {
		return err
	}
	defer file.Close()

	pw := &progressWriter{
		dest:  file,
		total: size,
	}

	var reader io.Reader = resp.Body
	if rateLimit != "" {
		rate, err := parseRateLimit(rateLimit)
		if err != nil {
			return fmt.Errorf("invalid rate limit: %s", rateLimit)
		}
		reader = &rateLimitedReader{reader: resp.Body, rateLimit: rate, startTime: time.Now()}
	}

	if showProgress {
		stop := pw.StartProgress()
		_, err = io.Copy(pw, reader)
		stop()
	} else {
		_, err = io.Copy(pw, reader)
	}
	if err != nil {
		return err
	}

	fmt.Printf("Downloaded [%s]\n", url)
	fmt.Printf("finished at %s\n", time.Now().Format("2006-01-02 15:04:05"))
	return nil
}
