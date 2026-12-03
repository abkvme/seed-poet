package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/abkvme/seed-poet/v2/data"
)

func TestWordlistHasEveryWordOnce(t *testing.T) {
	wl := BuildWordlist()
	seen := map[string]int{}
	for _, g := range append(append([]WordGroup{}, wl.Rhymes...), wl.Endings...) {
		if len(g.Words) < 2 {
			t.Errorf("group -%s has %d words", g.Key, len(g.Words))
		}
		for _, w := range g.Words {
			seen[w]++
		}
	}
	for _, w := range wl.Lone {
		seen[w]++
	}
	if wl.Total != len(data.BIP39) || len(seen) != len(data.BIP39) {
		t.Fatalf("total %d, unique %d, want %d", wl.Total, len(seen), len(data.BIP39))
	}
	for _, w := range data.BIP39 {
		if seen[w] != 1 {
			t.Errorf("%s listed %d times", w, seen[w])
		}
	}
}

func TestEnding(t *testing.T) {
	for w, want := range map[string]string{"face": "ace", "tree": "ee", "army": "y", "water": "er", "house": "ouse", "age": "age"} {
		if got := ending(w); got != want {
			t.Errorf("ending(%q) = %q, want %q", w, got, want)
		}
	}
}

func TestWordlistOrderedIsOfficialOrder(t *testing.T) {
	wl := BuildWordlist()
	if len(wl.Ordered) != len(data.BIP39) {
		t.Fatalf("ordered %d, want %d", len(wl.Ordered), len(data.BIP39))
	}
	for i, n := range wl.Ordered {
		if n.N != i+1 || n.Word != data.BIP39[i] {
			t.Fatalf("entry %d = %d %q, want %d %q", i, n.N, n.Word, i+1, data.BIP39[i])
		}
	}
}

// Metal backup plates keep only the first four letters: they must name exactly
// one word, and the built page must mark every word's code.
func TestWordlistCodesUniqueAndRendered(t *testing.T) {
	seen := map[string]string{}
	for _, w := range data.BIP39 {
		c, rest := code(w)
		if c+rest != w || len(c) > CodeLen || (len(w) >= CodeLen && len(c) != CodeLen) {
			t.Fatalf("code(%q) = %q + %q", w, c, rest)
		}
		if other, dup := seen[c]; dup {
			t.Fatalf("prefix %q shared by %s and %s", c, other, w)
		}
		seen[c] = w
	}
	page, err := os.ReadFile("dist/wordlist.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	for i, n := range BuildWordlist().Ordered {
		want := `<span class="n">` + strconv.Itoa(i+1) + `</span> <b class="c">` + n.Code + `</b>` + n.Rest + ` <span class="bin" translate="no">` + n.Bin + `</span></li>`
		if !strings.Contains(html, want) {
			t.Fatalf("dist/wordlist.html lacks %q (run go run ./cmd/buildweb)", want)
		}
	}
	if !strings.Contains(html, `id="metal"`) {
		t.Fatal("dist/wordlist.html lacks the metal backups section")
	}
}

// SP-35: /wordlist prints as a clean numbered list (button + print stylesheet + credit).
func TestWordlistPrintable(t *testing.T) {
	page, err := os.ReadFile("dist/wordlist.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	for _, want := range []string{`<body class="page-wordlist">`, `id="print-list" hidden>Print the list</button>`,
		`class="print-only print-head"`, `class="print-only print-foot"`, `OxiSoft`} {
		if !strings.Contains(html, want) {
			t.Errorf("dist/wordlist.html lacks %q (run go run ./cmd/buildweb)", want)
		}
	}
	css, err := os.ReadFile("static/css/site.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"main > :not(.word-index):not(.print-only)", "columns: 4;", "break-inside: avoid;", "page: wordlist;"} {
		if !strings.Contains(string(css), want) {
			t.Errorf("site.css lacks the /wordlist print rule %q", want)
		}
	}
	js, err := os.ReadFile("static/js/site.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(js), "getElementById('print-list')") || !strings.Contains(string(js), "window.print()") {
		t.Error("site.js lacks the Print the list handler")
	}
}

// SP-39: every row carries its 0-based index as 11 binary digits, and the
// page explains the rule; abandon and zoo are the two ends.
func TestWordlistBinary(t *testing.T) {
	ordered := BuildWordlist().Ordered
	seen := map[string]bool{}
	for i, n := range ordered {
		v, err := strconv.ParseInt(n.Bin, 2, 32)
		if err != nil || len(n.Bin) != Bits || int(v) != i || int(v) != n.N-1 {
			t.Fatalf("row %d %s: binary %q", n.N, n.Word, n.Bin)
		}
		seen[n.Bin] = true
	}
	if len(seen) != 2048 || ordered[0].Bin != "00000000000" || ordered[2047].Bin != "11111111111" || ordered[1].Bin != "00000000001" {
		t.Fatalf("binary ends: %q %q, %d unique", ordered[0].Bin, ordered[2047].Bin, len(seen))
	}
	page, err := os.ReadFile("dist/wordlist.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	if c := strings.Count(html, `<span class="bin" translate="no">`); c != 2048 {
		t.Fatalf("dist/wordlist.html has %d binary cells, want 2048 (run go run ./cmd/buildweb)", c)
	}
	for _, want := range []string{`id="binary"`, "128 bits of randomness plus a 4-bit checksum", "256 plus 8", `href="#binary"`} {
		if !strings.Contains(html, want) {
			t.Errorf("dist/wordlist.html lacks %q", want)
		}
	}
	js, err := os.ReadFile("static/js/site.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(js), "/^[01]{11}$/") || !strings.Contains(string(js), "parseInt(q, 2)") {
		t.Error("site.js find box lacks the 11-bit binary lookup")
	}
	css, err := os.ReadFile("static/css/site.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(css), "ol.word-index .bin {\n    display: none;") {
		t.Error("site.css must hide the binary column in print (keeps the 7-page printout)")
	}
}

// SP-37: the "Find a word" box is on the page, script-driven, with an input
// that has no name, no form and no autocomplete (same rules as /last-word).
func TestWordlistFindBoxRendered(t *testing.T) {
	page, err := os.ReadFile("dist/wordlist.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	for _, want := range []string{
		`<section class="lw wf" id="find" data-ttl="900" hidden>`,
		`<input id="wf-input" type="text" autocomplete="off" autocorrect="off" autocapitalize="off" spellcheck="false"`,
		`id="wf-run"`, `id="wf-clear"`, `id="wf-zero"`, `id="wf-result"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("dist/wordlist.html lacks %q (run go run ./cmd/buildweb)", want)
		}
	}
	box := html[strings.Index(html, `id="find"`):strings.Index(html, `id="rhymes"`)]
	if strings.Contains(box, "<form") || strings.Contains(box, "name=") || strings.Contains(box, "action=") {
		t.Fatal("find box must not have a form or named fields")
	}
	if strings.Index(html, `id="find"`) > strings.Index(html, `class="word-index"`) {
		t.Fatal("find box must come before the numbered list")
	}
}

// SP-38: the downloads are the official list (byte for byte, hash), JSON and CSV
// with 2048 rows in order and unique codes, linked from /wordlist with the hash.
func TestWordlistDownloads(t *testing.T) {
	txt, err := os.ReadFile("dist/" + DownloadTXT)
	if err != nil {
		t.Fatal(err)
	}
	if sum := sha256.Sum256(txt); hex.EncodeToString(sum[:]) != EnglishSHA256 {
		t.Fatalf("dist/%s sha256 %x, want the official %s", DownloadTXT, sum, EnglishSHA256)
	}
	if lines := strings.Split(strings.TrimSuffix(string(txt), "\n"), "\n"); len(lines) != 2048 || strings.Contains(string(txt), "\r") {
		t.Fatalf("english.txt: %d lines", len(lines))
	}
	js, err := os.ReadFile("dist/" + DownloadJSON)
	if err != nil {
		t.Fatal(err)
	}
	var words []string
	if err := json.Unmarshal(js, &words); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(words, data.BIP39) || !bytes.Equal(js, WordlistJSON()) {
		t.Fatalf("json: %d words, not the official order or stale dist", len(words))
	}
	csvb, err := os.ReadFile("dist/" + DownloadCSV)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(bytes.NewReader(csvb)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2049 || strings.Join(rows[0], ",") != "number,index,word,code4,binary11" {
		t.Fatalf("csv: %d rows, header %v", len(rows), rows[0])
	}
	codes := map[string]bool{}
	for i, r := range rows[1:] {
		w := data.BIP39[i]
		c, _ := code(w)
		if r[0] != strconv.Itoa(i+1) || r[1] != strconv.Itoa(i) || r[2] != w || r[3] != c || !strings.HasPrefix(w, r[3]) || r[4] != binary11(i) {
			t.Fatalf("csv row %d = %v", i+1, r)
		}
		codes[r[3]] = true
	}
	if len(codes) != 2048 {
		t.Fatalf("csv codes: %d unique", len(codes))
	}
	page, err := os.ReadFile("dist/wordlist.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	for _, want := range []string{`id="download"`, `href="/` + DownloadTXT + `" download="english.txt"`,
		`href="/` + DownloadJSON + `"`, `href="/` + DownloadCSV + `"`, `<code class="sha" translate="no">` + EnglishSHA256 + `</code>`} {
		if !strings.Contains(html, want) {
			t.Errorf("dist/wordlist.html lacks %q (run go run ./cmd/buildweb)", want)
		}
	}
	sw, err := os.ReadFile("dist/sw.js")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sw), "bip39-english") {
		t.Error("downloads must not be precached by the service worker")
	}
}
