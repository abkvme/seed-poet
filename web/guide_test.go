package web

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// Search snippets: Google cuts titles near 60 characters and descriptions near 155.
func TestTranslatedPageSnippetLengths(t *testing.T) {
	for _, tp := range translatedPages {
		for lang, txt := range tp.Text {
			if n := utf8.RuneCountInString(txt.Title); n > 60 {
				t.Errorf("%s %s: title has %d chars (max 60): %q", tp.Path, lang, n, txt.Title)
			}
			if n := utf8.RuneCountInString(txt.Description); n > 155 {
				t.Errorf("%s %s: description has %d chars (max 155): %q", tp.Path, lang, n, txt.Description)
			}
		}
	}
}

var ldScript = regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)

// SP-40: the guide explains what a seed phrase is, answers common questions,
// and carries Article (with dateModified) + BreadcrumbList structured data.
func TestGuideSectionsAndStructuredData(t *testing.T) {
	for _, file := range []string{"dist/guide/memorize-seed-phrase.html", "dist/es/guide/memorize-seed-phrase.html",
		"dist/pt/guide/memorize-seed-phrase.html"} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		html := string(b)
		for _, want := range []string{`id="what"`, `id="faq"`, `id="faq-should"`, `id="faq-forget"`,
			`href="/last-word"`, `href="/wordlist#metal"`} {
			if !strings.Contains(html, want) {
				t.Errorf("%s lacks %s (run go run ./cmd/buildweb)", file, want)
			}
		}
		if strings.Contains(html, "FAQPage") {
			t.Errorf("%s: no FAQPage markup (plain FAQ HTML only)", file)
		}
		m := ldScript.FindStringSubmatch(html)
		if m == nil {
			t.Fatalf("%s: no JSON-LD", file)
		}
		var doc struct {
			Graph []map[string]any `json:"@graph"`
		}
		if err := json.Unmarshal([]byte(m[1]), &doc); err != nil {
			t.Fatalf("%s: JSON-LD does not parse: %v", file, err)
		}
		types := map[string]map[string]any{}
		for _, n := range doc.Graph {
			if s, ok := n["@type"].(string); ok {
				types[s] = n
			}
		}
		art, ok := types["Article"]
		if !ok || types["BreadcrumbList"] == nil {
			t.Fatalf("%s: JSON-LD lacks Article or BreadcrumbList", file)
		}
		if art["datePublished"] == nil || art["dateModified"] != guideMemorizeModified || art["author"] == nil || art["publisher"] == nil {
			t.Errorf("%s: Article misses dates or author/publisher: %v", file, art)
		}
	}
	for _, file := range []string{"dist/wordlist.html", "dist/last-word.html"} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		main := string(b)
		if i := strings.Index(main, "<footer"); i > 0 {
			main = main[:i]
		}
		if !strings.Contains(main, `href="/guide/memorize-seed-phrase"`) {
			t.Errorf("%s: no in-body link to the guide", file)
		}
	}
}
