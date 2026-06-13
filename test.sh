#!/bin/bash
# Audit test suite for wget project

PASS=0
FAIL=0
BINARY=./wget

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

pass()    { echo -e "${GREEN}[PASS]${NC} $1"; PASS=$((PASS+1)); }
fail()    { echo -e "${RED}[FAIL]${NC} $1"; FAIL=$((FAIL+1)); }
skip()    { echo -e "${CYAN}[SKIP]${NC} $1"; }
section() { echo -e "\n${YELLOW}=== $1 ===${NC}"; }

# strip \r from binary output so grep anchors work on Windows too
capture() { "$@" 2>&1 | tr -d '\r'; }

# Detect Windows Git Bash / MSYS2 (path expansion breaks -X=/... args)
is_msys() { [[ "${OSTYPE}" == msys* ]] || [[ "${OSTYPE}" == cygwin* ]]; }

cleanup() {
    rm -f EMtmPFLWkAA8CIS.jpg go1.16.3.linux-amd64.tar.gz Sample.zip \
          test_20MB.zip 20MB.zip Image_20MB.zip Image_10MB.zip \
          meme.jpg wget-log downloads.txt wget.exe
    rm -rf ~/Downloads/test_20MB.zip corndog.io oct82.com trypap.com theuselessweb.com
}

check_output_format() {
    local out="$1" url="$2" filename="$3"

    echo "$out" | grep -qE "^start at [0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}" \
        && pass "start time format (yyyy-mm-dd hh:mm:ss)" \
        || fail "start time format"

    echo "$out" | grep -q "sending request, awaiting response\.\.\. status 200 OK" \
        && pass "status line (200 OK)" \
        || fail "status line"

    echo "$out" | grep -qE "^content size: [0-9]+ \[~[0-9]+\.[0-9]+MB\]" \
        && pass "content size (bytes + MB)" \
        || fail "content size format"

    echo "$out" | grep -q "saving file to: ./$filename" \
        && pass "saving file path (./filename)" \
        || fail "saving file path"

    echo "$out" | grep -q "Downloaded \[$url\]" \
        && pass "Downloaded [url] line" \
        || fail "Downloaded [url] line"

    echo "$out" | grep -qE "^finished at [0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}" \
        && pass "finished time format (yyyy-mm-dd hh:mm:ss)" \
        || fail "finished time format"
}

# ── Pre-flight ────────────────────────────────────────────────────────────────
if [ ! -f "$BINARY" ] && [ ! -f "${BINARY}.exe" ]; then
    echo -e "${RED}ERROR: binary '$BINARY' not found. Run 'go build -o wget .' first.${NC}"
    exit 1
fi

cleanup

# ── Basic download ────────────────────────────────────────────────────────────
section "Basic download"

URL1="https://pbs.twimg.com/media/EMtmPFLWkAA8CIS.jpg"
OUT1=$(capture $BINARY "$URL1")

[ -f "EMtmPFLWkAA8CIS.jpg" ] \
    && pass "file EMtmPFLWkAA8CIS.jpg downloaded" \
    || fail "file EMtmPFLWkAA8CIS.jpg not downloaded"
check_output_format "$OUT1" "$URL1" "EMtmPFLWkAA8CIS.jpg"

echo "$OUT1" | grep -qE "[0-9]+(\.[0-9]+)? (KiB|MiB) +/ +[0-9]+(\.[0-9]+)? (KiB|MiB)" \
    && pass "progress bar: amount (KiB/MiB)" \
    || fail "progress bar: amount missing"

echo "$OUT1" | grep -qE "[0-9]+\.[0-9]+%" \
    && pass "progress bar: percentage" \
    || fail "progress bar: percentage missing"

echo "$OUT1" | grep -qE " [0-9]+(s|m[0-9]+s|h[0-9]+m)" \
    && pass "progress bar: ETA" \
    || fail "progress bar: ETA missing"

# ── -O flag ───────────────────────────────────────────────────────────────────
section "-O flag (save under different name)"

OUT_O=$(capture $BINARY -O=meme.jpg "$URL1")
[ -f "meme.jpg" ] \
    && pass "-O=meme.jpg: file saved with correct name" \
    || fail "-O=meme.jpg: file not found"
echo "$OUT_O" | grep -q "saving file to: ./meme.jpg" \
    && pass "-O=meme.jpg: output shows correct path" \
    || fail "-O=meme.jpg: path in output wrong"

# ── -P flag ───────────────────────────────────────────────────────────────────
section "-P flag (save to directory)"

mkdir -p ~/Downloads
capture $BINARY -O=test_20MB.zip -P=~/Downloads/ \
    "https://assets.01-edu.org/wgetDataSamples/20MB.zip" > /dev/null
[ -f ~/Downloads/test_20MB.zip ] \
    && pass "-P ~/Downloads/: file found in target directory" \
    || fail "-P ~/Downloads/: file not found in target directory"

# ── --rate-limit ──────────────────────────────────────────────────────────────
section "--rate-limit flag"

check_speed_under() {
    local limit_arg="$1" limit_bytes="$2" label="$3"

    TMPOUT=$(timeout 15 $BINARY --rate-limit="$limit_arg" \
        "https://assets.01-edu.org/wgetDataSamples/20MB.zip" 2>&1 | tr -d '\r')
    rm -f 20MB.zip

    # Skip the first 3 speed readings — limiter needs a moment to stabilize
    OVER=$(echo "$TMPOUT" | grep -oE "[0-9]+\.[0-9]+ (KiB|MiB)/s" | tail -n +4 | awk -v lim="$limit_bytes" '
    {
        val = $1 + 0
        if ($2 == "MiB/s") val *= 1048576
        else val *= 1024
        if (val > lim * 1.10) print val
    }' | wc -l)

    [ "$OVER" -eq 0 ] \
        && pass "$label: speed stays within limit" \
        || fail "$label: speed exceeded limit in $OVER readings"
}

check_speed_under "300k" 307200  "--rate-limit=300k"
check_speed_under "700k" 716800  "--rate-limit=700k"
check_speed_under "2M"   2097152 "--rate-limit=2M"

# ── -B flag ───────────────────────────────────────────────────────────────────
section "-B flag (background download)"

rm -f wget-log 20MB.zip
TERM_OUT=$(capture $BINARY -B "https://assets.01-edu.org/wgetDataSamples/20MB.zip")

echo "$TERM_OUT" | grep -q 'Output will be written to "wget-log"' \
    && pass '-B: terminal shows Output will be written to "wget-log".' \
    || fail '-B: terminal output missing or wrong'

BLINES=$(echo "$TERM_OUT" | grep -vc "^$")
[ "$BLINES" -le 1 ] \
    && pass "-B: terminal is silent (no extra output)" \
    || fail "-B: terminal not silent ($BLINES non-empty lines)"

echo "  (waiting 30s for background download...)"
sleep 30

[ -f "20MB.zip" ] \
    && pass "-B: file downloaded in background" \
    || fail "-B: file not found after 30s"

if [ -f wget-log ]; then
    grep -q "^start at" wget-log         && pass "wget-log: 'start at' line present"    || fail "wget-log: 'start at' missing"
    grep -q "status 200 OK" wget-log     && pass "wget-log: 'status 200 OK' present"    || fail "wget-log: 'status 200 OK' missing"
    grep -q "^content size:" wget-log    && pass "wget-log: 'content size' present"     || fail "wget-log: 'content size' missing"
    grep -q "^saving file to:" wget-log  && pass "wget-log: 'saving file to' present"   || fail "wget-log: 'saving file to' missing"
    grep -q "^Downloaded \[" wget-log    && pass "wget-log: 'Downloaded [...]' present"  || fail "wget-log: 'Downloaded [...]' missing"
    grep -q "^finished at" wget-log      && pass "wget-log: 'finished at' line present"  || fail "wget-log: 'finished at' missing"
    ! grep -qE "[0-9]+ (KiB|MiB) +/" wget-log \
        && pass "wget-log: no progress bar (correct)" \
        || fail "wget-log: contains progress bar (should not)"
else
    fail "wget-log: file not created"
fi

# ── -i flag ───────────────────────────────────────────────────────────────────
section "-i flag (async multi-file download)"

rm -f Image_20MB.zip 20MB.zip Image_10MB.zip
cat > downloads.txt << 'EOF'
https://assets.01-edu.org/wgetDataSamples/Image_20MB.zip
https://assets.01-edu.org/wgetDataSamples/20MB.zip
https://assets.01-edu.org/wgetDataSamples/Image_10MB.zip
EOF

OUT_I=$(capture $BINARY -i=downloads.txt)

[ -f "Image_20MB.zip" ] && pass "-i: Image_20MB.zip downloaded" || fail "-i: Image_20MB.zip missing"
[ -f "20MB.zip" ]       && pass "-i: 20MB.zip downloaded"       || fail "-i: 20MB.zip missing"
[ -f "Image_10MB.zip" ] && pass "-i: Image_10MB.zip downloaded" || fail "-i: Image_10MB.zip missing"

# Async check: the smallest file (Image_10MB.zip = 10MB) should finish before
# the two ~20MB files, so the last finished should NOT be Image_10MB.zip.
LAST=$(echo "$OUT_I" | grep "^finished " | tail -1 | awk '{print $2}')
[ "$LAST" != "Image_10MB.zip" ] \
    && pass "-i: async confirmed (smallest file was not last: last=$LAST)" \
    || fail "-i: may not be async (smallest 10MB file finished last)"

echo "$OUT_I" | grep -q "^content size:" \
    && pass "-i: content size list shown" \
    || fail "-i: content size list missing"
echo "$OUT_I" | grep -q "Download finished:" \
    && pass "-i: 'Download finished' summary shown" \
    || fail "-i: 'Download finished' summary missing"

# ── --mirror ──────────────────────────────────────────────────────────────────
section "--mirror trypap.com (expected fs: css  img  index.html)"

rm -rf trypap.com
$BINARY --mirror https://trypap.com/ > /dev/null 2>&1
FS=$(ls trypap.com/ 2>/dev/null | sort | tr '\n' ' ' | sed 's/ $//')
[ "$FS" = "css img index.html" ] \
    && pass "--mirror trypap.com: fs matches (css img index.html)" \
    || fail "--mirror trypap.com: fs wrong — got '$FS'"

section "--mirror -X=/img trypap.com (expected fs: css  index.html)"

if is_msys; then
    skip "--mirror -X=/img: SKIPPED on Windows/MSYS2 (shell expands /img to Git install path)"
    skip "  → This test passes correctly on Linux"
else
    rm -rf trypap.com
    $BINARY --mirror -X=/img https://trypap.com/ > /dev/null 2>&1
    FS2=$(ls trypap.com/ 2>/dev/null | sort | tr '\n' ' ' | sed 's/ $//')
    [ "$FS2" = "css index.html" ] \
        && pass "--mirror -X=/img trypap.com: fs matches (css index.html)" \
        || fail "--mirror -X=/img trypap.com: fs wrong — got '$FS2'"
fi

section "--mirror --reject=gif oct82.com (no GIFs)"

rm -rf oct82.com
$BINARY --mirror --reject=gif https://oct82.com/ > /dev/null 2>&1
GIF_COUNT=$(find oct82.com -name "*.gif" 2>/dev/null | wc -l)
[ "$GIF_COUNT" -eq 0 ] \
    && pass "--mirror --reject=gif: zero GIF files downloaded" \
    || fail "--mirror --reject=gif: $GIF_COUNT GIF(s) found (should be 0)"

section "--mirror oct82.com (index.html present)"

rm -rf oct82.com
$BINARY --mirror https://oct82.com/ > /dev/null 2>&1
[ -f "oct82.com/index.html" ] \
    && pass "--mirror oct82.com: index.html present" \
    || fail "--mirror oct82.com: index.html missing"

section "--mirror --convert-links corndog.io"

rm -rf corndog.io
$BINARY --mirror --convert-links http://corndog.io/ > /dev/null 2>&1
[ -f "corndog.io/index.html" ] \
    && pass "--mirror --convert-links corndog.io: index.html present" \
    || fail "--mirror --convert-links corndog.io: index.html missing"

if [ -f "corndog.io/index.html" ]; then
    ABS=$(grep -oE '(href|src)="https?://corndog\.io[^"]*"' corndog.io/index.html | wc -l)
    [ "$ABS" -eq 0 ] \
        && pass "--convert-links: same-domain URLs rewritten to relative paths" \
        || fail "--convert-links: $ABS same-domain URL(s) not rewritten"
fi

# ── Summary ───────────────────────────────────────────────────────────────────
section "Summary"
TOTAL=$((PASS + FAIL))
echo -e "Passed: ${GREEN}$PASS${NC} / $TOTAL"
[ "$FAIL" -gt 0 ] && echo -e "Failed: ${RED}$FAIL${NC} / $TOTAL"
[ "$FAIL" -eq 0 ] && echo -e "${GREEN}All tests passed.${NC}"

cleanup
