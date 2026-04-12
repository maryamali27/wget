package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: wget <url>")
		os.Exit(1)
	}

	url := os.Args[1]

	err := download(url)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

func download(url string) error {
	fmt.Printf("Started at %s\n", time.Now().Format("2006-01-02 15:04:05"))

	fmt.Print("Sending request, awaiting response.. ")
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	fmt.Printf("Status, Code:%s\n", resp.Status)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Bad status: %s", resp.Status)
	}

	size := resp.ContentLength
	if size < 0 {
		fmt.Println("Content size: unknown")
	} else {
		fmt.Printf("Content size: %d [~%.2fMB]\n", size, float64(size)/1e6)
	}

	filename := path.Base(url)
	fmt.Printf("Saving file to: ./%s\n", filename)

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	pw := &progressWriter{
		dest:  file,
		total: size,
	}

	stop := pw.StartProgress()
	_, err = io.Copy(pw, resp.Body)
	stop()
	if err != nil {
		return err
	}

	fmt.Printf("Downloaded [%s]\n", url)
	fmt.Printf("Finished at %s\n", time.Now().Format("2006-01-02 15:04:05"))
	return nil
}
