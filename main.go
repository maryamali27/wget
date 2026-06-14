package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: wget <url>")
		os.Exit(1)
	}

	cfg := parseArgs(os.Args[1:])

	if cfg.background {
		if err := runBackground(os.Args[1:]); err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		return
	}

	if cfg.inputFile != "" {
		if err := downloadFromFile(cfg.inputFile); err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		return
	}

	if cfg.url == "" {
		fmt.Println("Usage: wget <url>")
		os.Exit(1)
	}

	if cfg.mirror {
		if err := mirrorSite(cfg.url, cfg.rejectExts, cfg.excludePaths, cfg.convertLinks); err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		return
	}

	if err := download(cfg.url, cfg.outputName, cfg.outputDir, cfg.rateLimit, !cfg.noProgress); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
