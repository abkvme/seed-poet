package web

import (
	"html/template"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/abkvme/seed-poet/v2/data"
)

// WordGroup is one group on the /wordlist page.
type WordGroup struct {
	Key   string // shown as "-key"
	Label string // optional note, e.g. "unstressed"
	Words []string
}

// Wordlist is the content of the /wordlist page: every BIP39 word exactly once.
type Wordlist struct {
	Rhymes  []WordGroup // the phonetic rhyme groups Seed Poet uses to end its lines
	Endings []WordGroup // every other word, grouped by its spelled ending
	Lone    []string    // words whose spelled ending no other remaining word shares
	Ordered []Numbered  // the whole list in official order, numbered 1..2048
	Total   int
}

// Numbered is one word of the official list with its 1-based number. Code is
// the word's first four letters (the whole word when shorter), unique across
// the list, which is what metal backup plates keep; Rest is the remainder.
// Bin is the 0-based index in 11 bits, what binary (punched) plates store.
type Numbered struct {
	N    int
	Word string
	Code string
	Rest string
	Bin  string
}

// Bits is how many bits one BIP39 word stands for (2^11 = 2048).
const Bits = 11

// binary11 is a 0-based index as 11 binary digits, highest bit first.
func binary11(i int) string {
	s := strconv.FormatInt(int64(i), 2)
	return strings.Repeat("0", Bits-len(s)) + s
}

// CodeLen is how many leading letters identify a BIP39 English word.
const CodeLen = 4

// code splits a word into its unique prefix and the rest.
func code(w string) (string, string) {
	if len(w) <= CodeLen {
		return w, ""
	}
	return w[:CodeLen], w[CodeLen:]
}

var endingRE = regexp.MustCompile(`[aeiouy]+[^aeiouy]*$`)

// ending is a word's spelled rhyme part: its last vowel group and what follows,
// with a silent final "e" kept on the consonants before it ("face" -> "ace").
func ending(w string) string {
	if strings.HasSuffix(w, "e") && len(w) > 2 {
		stem := w[:len(w)-1]
		if m := endingRE.FindString(stem); m != "" && !strings.ContainsAny(m[len(m)-1:], "aeiouy") {
			return m + "e"
		}
	}
	if m := endingRE.FindString(w); m != "" {
		return m
	}
	return w
}

// BuildWordlist groups all 2048 BIP39 words by rhyme. Output is deterministic.
func BuildWordlist() Wordlist {
	var wl Wordlist
	seen := map[string]bool{}
	for _, g := range data.Rhymes {
		wg := WordGroup{Key: g.Key}
		if k, label, ok := strings.Cut(g.Key, "_"); ok {
			wg.Key, wg.Label = k, label
		}
		if g.Key == "shun" {
			wg.Label = "tion, sion"
		}
		for _, w := range g.Words {
			if !seen[w] {
				seen[w] = true
				wg.Words = append(wg.Words, w)
			}
		}
		sort.Strings(wg.Words)
		if len(wg.Words) > 0 {
			wl.Rhymes = append(wl.Rhymes, wg)
		}
	}
	byEnd := map[string][]string{}
	for _, w := range data.BIP39 {
		if !seen[w] {
			e := ending(w)
			byEnd[e] = append(byEnd[e], w)
		}
	}
	keys := make([]string, 0, len(byEnd))
	for k := range byEnd {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		ws := byEnd[k]
		if len(ws) == 1 {
			wl.Lone = append(wl.Lone, ws[0])
			continue
		}
		wl.Endings = append(wl.Endings, WordGroup{Key: k, Words: ws})
	}
	sort.Strings(wl.Lone)
	for _, g := range wl.Rhymes {
		wl.Total += len(g.Words)
	}
	for _, g := range wl.Endings {
		wl.Total += len(g.Words)
	}
	wl.Total += len(wl.Lone)
	for i, w := range data.BIP39 {
		c, rest := code(w)
		wl.Ordered = append(wl.Ordered, Numbered{N: i + 1, Word: w, Code: c, Rest: rest, Bin: binary11(i)})
	}
	return wl
}

func wordlistLD() template.JS {
	return ld(map[string]any{
		"@context": "https://schema.org",
		"@graph": []any{
			map[string]any{
				"@type":       "WebPage",
				"@id":         Site + "/wordlist#page",
				"url":         Site + "/wordlist",
				"name":        "BIP39 word list, numbered, with 4-letter codes and 11-bit binary, grouped by rhyme",
				"isPartOf":    map[string]string{"@id": Site + "/#website"},
				"inLanguage":  "en",
				"description": wordlistDesc,
			},
			map[string]any{
				"@type": "BreadcrumbList",
				"itemListElement": []any{
					map[string]any{"@type": "ListItem", "position": 1, "name": "Seed Poet", "item": Site + "/"},
					map[string]any{"@type": "ListItem", "position": 2, "name": "BIP39 word list", "item": Site + "/wordlist"},
				},
			},
		},
	})
}

const wordlistDesc = "All 2048 BIP39 English words, numbered 1 to 2048 with each word's unique 4-letter code " +
	"and 11-bit binary index for metal backups: look up a number, code or binary, print the list, download it (txt, JSON, CSV) or browse the words by rhyme."

// EnglishSHA256 is the SHA-256 of the official BIP39 english.txt (bitcoin/bips),
// shown on /wordlist next to the download; a test checks the served file against it.
const EnglishSHA256 = "2f5eed53a4727b4bf8880d8f3f199efc90e58503646d9ff8eff3a2ed3b24dbda"

// Download files of the BIP39 English list, written by cmd/buildweb at the site root.
const (
	DownloadTXT  = "bip39-english.txt"  // byte-identical copy of data/english.txt
	DownloadJSON = "bip39-english.json" // JSON array of the 2048 words in order
	DownloadCSV  = "bip39-english.csv"  // number,index,word,code4,binary11
)

// WordlistJSON is the list as a JSON array, one word per line, in official order.
func WordlistJSON() []byte {
	var b strings.Builder
	b.WriteString("[\n")
	for i, w := range data.BIP39 {
		b.WriteString(`  "` + w + `"`)
		if i < len(data.BIP39)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("]\n")
	return []byte(b.String())
}

// WordlistCSV is the list as CSV: 1-based number, 0-based index, word, 4-letter code,
// 11-bit binary index (added last in SP-39 so earlier columns keep their place).
func WordlistCSV() []byte {
	var b strings.Builder
	b.WriteString("number,index,word,code4,binary11\n")
	for i, w := range data.BIP39 {
		c, _ := code(w)
		b.WriteString(strconv.Itoa(i+1) + "," + strconv.Itoa(i) + "," + w + "," + c + "," + binary11(i) + "\n")
	}
	return []byte(b.String())
}

var builtWordlist *Wordlist

func wordlist() *Wordlist {
	if builtWordlist == nil {
		wl := BuildWordlist()
		builtWordlist = &wl
	}
	return builtWordlist
}
