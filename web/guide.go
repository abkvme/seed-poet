package web

import "html/template"

const guideMemorizePath = "/guide/memorize-seed-phrase"

const guideMemorizeDesc = "Should you memorize your seed phrase? How to learn a 12 or 24-word mnemonic phrase " +
	"by heart, and why memory is a second copy, never the only backup."

// guideMemorizeModified is the Article dateModified: bump it on every content change.
const guideMemorizeModified = "2026-12-04"

func guideMemorizeLD(lang, path string, t pageText) template.JS {
	return ld(map[string]any{
		"@context": "https://schema.org",
		"@graph": []any{
			map[string]any{
				"@type":            "Article",
				"@id":              Site + path + "#article",
				"url":              Site + path,
				"headline":         t.OGTitle,
				"description":      t.Description,
				"inLanguage":       lang,
				"isPartOf":         map[string]string{"@id": Site + "/#website"},
				"about":            map[string]string{"@id": Site + "/#app"},
				"author":           map[string]string{"@id": "https://oxisoft.io/#organization"},
				"publisher":        map[string]string{"@id": "https://oxisoft.io/#organization"},
				"datePublished":    "2026-11-19",
				"dateModified":     guideMemorizeModified,
				"mainEntityOfPage": Site + path,
				"image":            Site + "/og.png",
			},
			org,
			breadcrumb(lang, path, t.Crumb),
		},
	})
}
