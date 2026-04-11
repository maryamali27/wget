package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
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
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	filename := path.Base(url)

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return err
	}

	fmt.Printf("saved %s\n", filename)
	return nil
}
