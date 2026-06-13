package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"golang.org/x/net/html"
)

var cssURLRe = regexp.MustCompile(`url\(\s*['"]?([^'")]+)['"]?\s*\)`)

type crawler struct {
	base         *url.URL
	rejectExts   map[string]bool
	excludePaths []string
	convertLinks bool
	visited      map[string]bool
	mu           sync.Mutex
	sem          chan struct{}
}

func mirrorSite(rawURL string, rejectExts, excludePaths []string, convertLinks bool) error {
	base, err := url.Parse(rawURL)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(base.Host, 0755); err != nil {
		return err
	}

	rejectMap := make(map[string]bool)
	for _, ext := range rejectExts {
		e := strings.ToLower(strings.TrimSpace(ext))
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		rejectMap[e] = true
	}

	c := &crawler{
		base:         base,
		rejectExts:   rejectMap,
		excludePaths: excludePaths,
		convertLinks: convertLinks,
		visited:      make(map[string]bool),
		sem:          make(chan struct{}, 8),
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go c.crawl(rawURL, &wg)
	wg.Wait()

	fmt.Printf("mirror of %s saved to ./%s/\n", rawURL, base.Host)
	return nil
}

func (c *crawler) crawl(rawURL string, wg *sync.WaitGroup) {
	defer wg.Done()

	u, err := url.Parse(rawURL)
	if err != nil {
		return
	}
	u.Fragment = ""
	normalized := u.String()

	c.mu.Lock()
	if c.visited[normalized] {
		c.mu.Unlock()
		return
	}
	c.visited[normalized] = true
	c.mu.Unlock()

	// only same-domain URLs
	if u.Host != "" && u.Host != c.base.Host {
		return
	}

	// skip excluded paths
	for _, ex := range c.excludePaths {
		ex = strings.TrimRight(strings.TrimSpace(ex), "/")
		if strings.HasPrefix(u.Path, ex+"/") || u.Path == ex {
			return
		}
	}

	// skip rejected extensions
	ext := strings.ToLower(filepath.Ext(u.Path))
	if ext != "" && c.rejectExts[ext] {
		return
	}

	c.sem <- struct{}{}
	defer func() { <-c.sem }()

	resp, err := http.Get(normalized)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	localPath := urlToLocalPath(c.base.Host, u)
	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return
	}

	contentType := resp.Header.Get("Content-Type")
	switch {
	case strings.Contains(contentType, "text/html"):
		c.saveHTML(resp.Body, u, localPath, wg)
	case strings.Contains(contentType, "text/css"):
		c.saveCSS(resp.Body, u, localPath, wg)
	default:
		saveFile(resp.Body, localPath)
	}
}

func (c *crawler) saveHTML(body io.Reader, pageURL *url.URL, localPath string, wg *sync.WaitGroup) {
	data, err := io.ReadAll(body)
	if err != nil {
		return
	}

	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return
	}

	links := extractLinks(doc, pageURL, c.base)

	if c.convertLinks {
		convertLinksInDoc(doc, pageURL, c.base)
	}

	var buf bytes.Buffer
	html.Render(&buf, doc)
	if err := os.WriteFile(localPath, buf.Bytes(), 0644); err != nil {
		return
	}

	fmt.Printf("saved: %s\n", localPath)

	for _, link := range links {
		abs, err := pageURL.Parse(link)
		if err != nil {
			continue
		}
		abs.Fragment = ""
		if abs.Host == c.base.Host {
			wg.Add(1)
			go c.crawl(abs.String(), wg)
		}
	}
}

func (c *crawler) saveCSS(body io.Reader, pageURL *url.URL, localPath string, wg *sync.WaitGroup) {
	data, err := io.ReadAll(body)
	if err != nil {
		return
	}

	if err := os.WriteFile(localPath, data, 0644); err != nil {
		return
	}
	fmt.Printf("saved: %s\n", localPath)

	for _, match := range cssURLRe.FindAllSubmatch(data, -1) {
		ref := strings.TrimSpace(string(match[1]))
		if ref == "" || strings.HasPrefix(ref, "data:") {
			continue
		}
		abs, err := pageURL.Parse(ref)
		if err != nil || abs.Host != c.base.Host {
			continue
		}
		abs.Fragment = ""
		wg.Add(1)
		go c.crawl(abs.String(), wg)
	}
}

func saveFile(body io.Reader, localPath string) {
	f, err := os.Create(localPath)
	if err != nil {
		return
	}
	defer f.Close()
	io.Copy(f, body)
	fmt.Printf("saved: %s\n", localPath)
}

func urlToLocalPath(host string, u *url.URL) string {
	p := u.Path
	switch {
	case p == "" || p == "/":
		p = "/index.html"
	case strings.HasSuffix(p, "/"):
		p += "index.html"
	case filepath.Ext(p) == "":
		p += "/index.html"
	}
	return filepath.Join(host, filepath.FromSlash(p))
}

func extractLinks(doc *html.Node, pageURL, base *url.URL) []string {
	var links []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			for _, a := range n.Attr {
				if a.Val == "" {
					continue
				}
				tag := n.Data
				if (tag == "a" || tag == "link") && a.Key == "href" {
					links = append(links, a.Val)
				}
				if tag == "img" && a.Key == "src" {
					links = append(links, a.Val)
				}
			}
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			walk(ch)
		}
	}
	walk(doc)
	return links
}

func convertLinksInDoc(doc *html.Node, pageURL, base *url.URL) {
	localPagePath := urlToLocalPath(base.Host, pageURL)
	localPageDir := filepath.Dir(localPagePath)

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			for i, a := range n.Attr {
				if a.Key != "href" && a.Key != "src" {
					continue
				}
				abs, err := pageURL.Parse(a.Val)
				if err != nil || abs.Host != base.Host {
					continue
				}
				target := urlToLocalPath(base.Host, abs)
				rel, err := filepath.Rel(localPageDir, target)
				if err == nil {
					n.Attr[i].Val = filepath.ToSlash(rel)
				}
			}
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			walk(ch)
		}
	}
	walk(doc)
}
