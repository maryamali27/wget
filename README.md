# wget

A Go implementation of the GNU `wget` utility that supports file downloading, background mode, rate limiting, concurrent multi-file downloads, and full website mirroring.

## Build

```sh
go build -o wget .
```

## Usage

```sh
./wget [flags] <url>
```

---

## Basic Download

Downloads a file and saves it using the filename from the URL.

```sh
./wget https://pbs.twimg.com/media/EMtmPFLWkAA8CIS.jpg
```

Output:

```
start at 2026-06-14 00:36:55
sending request, awaiting response... status 200 OK
content size: 56370 [~0.06MB]
saving file to: ./EMtmPFLWkAA8CIS.jpg
 55.05 KiB / 55.05 KiB [==================================================] 100.00% 1.24 MiB/s 0s
Downloaded [https://pbs.twimg.com/media/EMtmPFLWkAA8CIS.jpg]
finished at 2026-06-14 00:36:56
```

---

## Flags

### `-O=<name>` — Save under a different filename

```sh
./wget -O=meme.jpg https://pbs.twimg.com/media/EMtmPFLWkAA8CIS.jpg
```

### `-P=<dir>` — Save to a specific directory

The directory is created automatically if it does not exist.

```sh
./wget -P=~/Downloads/ -O=meme.jpg https://pbs.twimg.com/media/EMtmPFLWkAA8CIS.jpg
```

### `--rate-limit=<speed>` — Cap the download speed

Accepts `k` (kilobytes/s) and `M` (megabytes/s) suffixes.

```sh
./wget --rate-limit=400k https://assets.01-edu.org/wgetDataSamples/20MB.zip
./wget --rate-limit=2M   https://assets.01-edu.org/wgetDataSamples/20MB.zip
```

### `-B` — Run in background

Starts the download in the background and writes all output to `wget-log`. The terminal only prints one line and returns immediately.

```sh
./wget -B https://assets.01-edu.org/wgetDataSamples/20MB.zip
# Output will be written to "wget-log".
```

Check progress:

```sh
cat wget-log
```

```
start at 2026-06-14 00:26:09
sending request, awaiting response... status 200 OK
content size: 20900490 [~20.90MB]
saving file to: ./20MB.zip
Downloaded [https://assets.01-edu.org/wgetDataSamples/20MB.zip]
finished at 2026-06-14 00:26:12
```

### `-i=<file>` — Download multiple URLs concurrently

All URLs in the file are downloaded at the same time.

```sh
cat downloads.txt
# https://assets.01-edu.org/wgetDataSamples/Image_20MB.zip
# https://assets.01-edu.org/wgetDataSamples/20MB.zip
# https://assets.01-edu.org/wgetDataSamples/Image_10MB.zip

./wget -i=downloads.txt
```

Output:

```
content size: [21312428, 20900490, 10484414]
finished Image_10MB.zip
finished 20MB.zip
finished Image_20MB.zip

Download finished: [https://... https://... https://...]
```

---

## Website Mirroring

### `--mirror` — Download an entire website

Crawls and saves the full site into a folder named after the domain. Follows `<a href>`, `<link href>`, `<img src>`, and CSS `url()` references recursively, staying within the same domain.

```sh
./wget --mirror https://trypap.com/
```

Result:

```
trypap.com/
├── css/
│   └── style.css
├── img/
│   └── help.png
└── index.html
```

### `--reject=<ext,...>` / `-R=<ext,...>` — Skip file types

```sh
./wget --mirror --reject=gif https://oct82.com/
```

### `--exclude=<path,...>` / `-X=<path,...>` — Skip URL paths

```sh
./wget --mirror -X=/img https://trypap.com/
```

### `--convert-links` — Rewrite links for offline viewing

Converts all same-domain `href` and `src` attributes in downloaded HTML to relative paths so the site works without an internet connection.

```sh
./wget --mirror --convert-links http://corndog.io/
```

### Combining flags

```sh
./wget --mirror --convert-links --reject=gif -X=/assets https://example.com/
```
