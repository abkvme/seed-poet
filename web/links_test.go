package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// SP-45: every indexable page (and 404) links to the site's tools from the
// shared footer, so crawlers that land on any page, home above all, find them.
func TestEveryPageLinksTheTools(t *testing.T) {
	n := 0
	for _, p := range Pages() {
		if !p.InSitemap && p.Path != "/404" {
			continue
		}
		n++
		b, err := os.ReadFile(filepath.Join("dist", p.File))
		if err != nil {
			t.Fatal(err)
		}
		html := string(b)
		for _, want := range []string{`href="/last-word"`, `href="/wordlist"`, `/guide/memorize-seed-phrase"`} {
			if !strings.Contains(html, want) {
				t.Errorf("%s lacks a link %s (run go run ./cmd/buildweb)", p.File, want)
			}
		}
		self := `href="/last-word" aria-current="page"`
		if (p.Path == "/last-word") != strings.Contains(html, self) {
			t.Errorf("%s: footer link to /last-word should carry aria-current only on /last-word itself", p.File)
		}
	}
	if n < 10 {
		t.Errorf("checked %d pages, expected the 9 sitemap pages + 404", n)
	}
}
