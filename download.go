package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"runtime"
	"strings"
	"sync"
	"time"
)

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

	pw := &progressWriter{dest: file, total: size}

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
			line = strings.TrimPrefix(line, "\xef\xbb\xbf")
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
