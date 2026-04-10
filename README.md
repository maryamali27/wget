# wget project

## Person A — core downloader

1. set up the project: `go mod init wget`, create `main.go`
2. make a basic download work — send a GET request to a URL and save the file
3. add the output format:
   - print start time (`start at yyyy-mm-dd hh:mm:ss`)
   - print the response status (`sending request, awaiting response... status 200 OK`)
   - print the file size in bytes and MB
   - print where the file is being saved (`saving file to: ./filename`)
   - print finish time
4. add a progress bar that shows bytes downloaded, percentage, speed, and time left
5. add the `-O` flag to save the file under a different name
6. add the `-P` flag to save the file to a specific directory
7. add the `--rate-limit` flag to cap download speed (handle `k` and `M` suffixes)
8. add the `-B` flag to run the download in the background and write all output to `wget-log`

---

## Person B — multi-download and mirror

1. add the `-i` flag — read a file of URLs and download all of them at the same time using goroutines
2. add the `--mirror` flag:
   - download the HTML of the given URL
   - parse it and find all links in `<a href>`, `<img src>`, and `<link href>` tags
   - download each linked file and repeat recursively for pages on the same domain
   - save everything into a folder named after the domain (e.g. `www.example.com/`)
   - keep track of visited URLs so you don't loop forever
3. add the `-R` flag (used with `--mirror`) — skip files with certain extensions (e.g. `-R=jpg,gif`)
4. add the `-X` flag (used with `--mirror`) — skip certain paths (e.g. `-X=/js,/assets`)
5. add the `--convert-links` flag (used with `--mirror`) — rewrite links in downloaded HTML files to point to local files instead of remote URLs
