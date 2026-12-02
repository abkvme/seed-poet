package web

import (
	"os"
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
		want := `<span class="n">` + strconv.Itoa(i+1) + `</span> <b class="c">` + n.Code + `</b>` + n.Rest + `</li>`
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
