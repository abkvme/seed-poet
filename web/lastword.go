package web

import "html/template"

const lastWordDesc = "Find every valid last word of a BIP39 seed phrase: enter 11 or 23 words and get the " +
	"128 or 8 words that complete the checksum, numbered. Runs in your browser, nothing is sent."

func lastWordLD() template.JS {
	return ld(map[string]any{
		"@context": "https://schema.org",
		"@graph": []any{
			map[string]any{
				"@type":       "WebPage",
				"@id":         Site + "/last-word#page",
				"url":         Site + "/last-word",
				"name":        "BIP39 last word (checksum) calculator",
				"isPartOf":    map[string]string{"@id": Site + "/#website"},
				"inLanguage":  "en",
				"description": lastWordDesc,
				"mainEntity":  map[string]string{"@id": Site + "/last-word#app"},
			},
			map[string]any{
				"@type":               "WebApplication",
				"@id":                 Site + "/last-word#app",
				"name":                "BIP39 last word calculator",
				"url":                 Site + "/last-word",
				"description":         lastWordDesc,
				"applicationCategory": "SecurityApplication",
				"operatingSystem":     "Any (web browser)",
				"browserRequirements": "Requires JavaScript",
				"isAccessibleForFree": true,
				"offers":              map[string]any{"@type": "Offer", "price": "0", "priceCurrency": "USD"},
				"publisher":           map[string]string{"@id": "https://oxisoft.io/#organization"},
			},
			map[string]any{
				"@type": "BreadcrumbList",
				"itemListElement": []any{
					map[string]any{"@type": "ListItem", "position": 1, "name": "Seed Poet", "item": Site + "/"},
					map[string]any{"@type": "ListItem", "position": 2, "name": "BIP39 last word calculator", "item": Site + "/last-word"},
				},
			},
		},
	})
}
