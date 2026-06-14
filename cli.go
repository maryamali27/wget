package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type config struct {
	outputName   string
	outputDir    string
	rateLimit    string
	background   bool
	inputFile    string
	mirror       bool
	rejectExts   []string
	excludePaths []string
	convertLinks bool
	noProgress   bool
	url          string
}

func parseArgs(args []string) config {
	var cfg config
	for _, arg := range args {
		switch {
		case strings.HasPrefix(arg, "-O="):
			cfg.outputName = strings.TrimPrefix(arg, "-O=")
		case strings.HasPrefix(arg, "-P="):
			cfg.outputDir = strings.TrimPrefix(arg, "-P=")
		case strings.HasPrefix(arg, "--rate-limit="):
			cfg.rateLimit = strings.TrimPrefix(arg, "--rate-limit=")
		case arg == "-B":
			cfg.background = true
		case strings.HasPrefix(arg, "-i="):
			cfg.inputFile = strings.TrimPrefix(arg, "-i=")
		case arg == "--mirror":
			cfg.mirror = true
		case strings.HasPrefix(arg, "-R="):
			cfg.rejectExts = strings.Split(strings.TrimPrefix(arg, "-R="), ",")
		case strings.HasPrefix(arg, "--reject="):
			cfg.rejectExts = strings.Split(strings.TrimPrefix(arg, "--reject="), ",")
		case strings.HasPrefix(arg, "-X="):
			cfg.excludePaths = strings.Split(strings.TrimPrefix(arg, "-X="), ",")
		case strings.HasPrefix(arg, "--exclude="):
			cfg.excludePaths = strings.Split(strings.TrimPrefix(arg, "--exclude="), ",")
		case arg == "--convert-links":
			cfg.convertLinks = true
		case arg == "--no-progress":
			cfg.noProgress = true
		default:
			cfg.url = arg
		}
	}
	return cfg
}

func runBackground(originalArgs []string) error {
	args := make([]string, 0, len(originalArgs))
	for _, arg := range originalArgs {
		if arg != "-B" {
			args = append(args, arg)
		}
	}
	args = append(args, "--no-progress")

	logFile, err := os.Create("wget-log")
	if err != nil {
		return fmt.Errorf("error creating wget-log: %w", err)
	}

	self, err := os.Executable()
	if err != nil {
		self = os.Args[0]
	}
	// On Windows, exec.Command rejects executables without a .exe extension even
	// when given an absolute path. If the resolved path is not runnable, copy the
	// binary to a sibling .exe file and use that for the subprocess.
	if _, lookErr := exec.LookPath(self); lookErr != nil {
		alt := self + ".exe"
		if _, statErr := os.Stat(alt); os.IsNotExist(statErr) {
			if data, readErr := os.ReadFile(self); readErr == nil {
				_ = os.WriteFile(alt, data, 0755)
			}
		}
		self = alt
	}

	cmd := exec.Command(self, args...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("error starting background process: %w", err)
	}

	fmt.Println(`Output will be written to "wget-log".`)
	return nil
}
