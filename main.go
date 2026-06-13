package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"runtime"
	"strings"
	"sync"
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
	var inputFile string
	var mirror bool
	var rejectExts []string
	var excludePaths []string
	var convertLinks bool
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
		case strings.HasPrefix(arg, "-i="):
			inputFile = strings.TrimPrefix(arg, "-i=")
		case arg == "--mirror":
			mirror = true
		case strings.HasPrefix(arg, "-R="):
			rejectExts = strings.Split(strings.TrimPrefix(arg, "-R="), ",")
		case strings.HasPrefix(arg, "--reject="):
			rejectExts = strings.Split(strings.TrimPrefix(arg, "--reject="), ",")
		case strings.HasPrefix(arg, "-X="):
			excludePaths = strings.Split(strings.TrimPrefix(arg, "-X="), ",")
		case strings.HasPrefix(arg, "--exclude="):
			excludePaths = strings.Split(strings.TrimPrefix(arg, "--exclude="), ",")
		case arg == "--convert-links":
			convertLinks = true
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
			fmt.Println("Error starting background process:", err)
			os.Exit(1)
		}

		fmt.Println(`Output will be written to "wget-log".`)
		return
	}

	if inputFile != "" {
		if err := downloadFromFile(inputFile); err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		return
	}

	if url == "" {
		fmt.Println("Usage: wget <url>")
		os.Exit(1)
	}

	if mirror {
		if err := mirrorSite(url, rejectExts, excludePaths, convertLinks); err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		return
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
		} else if runtime.GOOS == "windows" && len(dir) >= 3 && dir[0] == '/' && ((dir[1] >= 'a' && dir[1] <= 'z') || (dir[1] >= 'A' && dir[1] <= 'Z')) && dir[2] == '/' {
			// Convert MSYS2/Git Bash POSIX drive paths (/c/Users/...) to Windows paths (C:\Users\...)
			dir = strings.ToUpper(string(dir[1])) + ":" + strings.ReplaceAll(dir[2:], "/", "\\")
		}
		savePath = strings.TrimRight(dir, "/\\") + "/" + filename
	}
	fmt.Printf("saving file to: %s\n", savePath)

	if idx := strings.LastIndexAny(savePath, "/\\"); idx > 0 {
		if err := os.MkdirAll(savePath[:idx], 0755); err != nil {
			return err
		}
	}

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

func downloadFromFile(filename string) error {
	f, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	var urls []string
	scanner := bufio.NewScanner(f)
	first := true
	for scanner.Scan() {
		line := scanner.Text()
		if first {
			line = strings.TrimPrefix(line, "\xef\xbb\xbf") // strip UTF-8 BOM
			first = false
		}
		line = strings.TrimSpace(line)
		if line != "" {
			urls = append(urls, line)
		}
	}

	if len(urls) == 0 {
		return fmt.Errorf("no URLs found in %s", filename)
	}

	sizes := make([]int64, len(urls))
	for i, u := range urls {
		if resp, err := http.Head(u); err == nil {
			sizes[i] = resp.ContentLength
			resp.Body.Close()
		}
	}

	sizeParts := make([]string, len(sizes))
	for i, s := range sizes {
		sizeParts[i] = fmt.Sprintf("%d", s)
	}
	fmt.Printf("content size: [%s]\n", strings.Join(sizeParts, ", "))

	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, u := range urls {
		wg.Add(1)
		go func(rawURL string) {
			defer wg.Done()
			fname := path.Base(rawURL)

			resp, err := http.Get(rawURL)
			if err != nil {
				mu.Lock()
				fmt.Printf("error downloading %s: %v\n", rawURL, err)
				mu.Unlock()
				return
			}
			defer resp.Body.Close()

			file, err := os.Create(fname)
			if err != nil {
				mu.Lock()
				fmt.Printf("error creating %s: %v\n", fname, err)
				mu.Unlock()
				return
			}
			defer file.Close()

			if _, err := io.Copy(file, resp.Body); err != nil {
				mu.Lock()
				fmt.Printf("error writing %s: %v\n", fname, err)
				mu.Unlock()
				return
			}

			mu.Lock()
			fmt.Printf("finished %s\n", fname)
			mu.Unlock()
		}(u)
	}

	wg.Wait()
	fmt.Printf("\nDownload finished: %v\n", urls)
	return nil
}
