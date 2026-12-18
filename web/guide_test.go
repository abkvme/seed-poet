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
	testBackupSection(t)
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

var testSection = regexp.MustCompile(`(?s)<h2 id="test">(.*?)<h2 `)

// SP-47: "How to test your seed phrase backup" in every language: own heading,
// links to the word list and the last-word page inside the section, a FAQ entry
// pointing at it, the never-type-it-online warning, and no input on the page.
func testBackupSection(t *testing.T) {
	t.Helper()
	heads := map[string]string{
		"dist/guide/memorize-seed-phrase.html":    "How to test your seed phrase backup",
		"dist/es/guide/memorize-seed-phrase.html": "Cómo probar la copia de tu frase semilla",
		"dist/pt/guide/memorize-seed-phrase.html": "Como testar o backup da sua frase-semente",
	}
	for file, head := range heads {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		html := string(b)
		m := testSection.FindStringSubmatch(html)
		if m == nil {
			t.Errorf("%s: no backup-test section (run go run ./cmd/buildweb)", file)
			continue
		}
		sec := m[1]
		if !strings.HasPrefix(sec, head+"</h2>") {
			t.Errorf("%s: backup-test heading is not %q", file, head)
		}
		for _, want := range []string{`href="/wordlist"`, `href="/last-word"`} {
			if !strings.Contains(sec, want) {
				t.Errorf("%s: backup-test section lacks %s", file, want)
			}
		}
		if !strings.Contains(sec, "<strong>Never</strong>") && !strings.Contains(sec, "<strong>Nunca</strong>") {
			t.Errorf("%s: backup-test section lacks the never-type-it-online warning", file)
		}
		if !strings.Contains(html, `id="faq-check"`) || !strings.Contains(html, `href="#test"`) {
			t.Errorf("%s: no FAQ entry pointing at the backup-test section", file)
		}
		if strings.Contains(html, "<input") || strings.Contains(html, "<textarea") {
			t.Errorf("%s: the guide must not have an input field", file)
		}
	}
}
