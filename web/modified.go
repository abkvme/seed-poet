package web

// pageMod is when a sitemap page's content last changed, and the files that
// make up that content.
type pageMod struct {
	Date    string   // YYYY-MM-DD, the sitemap <lastmod>
	Sources []string // paths relative to web/; TestPageModifiedSources checks Date against their git history
}

// pageModified is the one source of truth for sitemap <lastmod> (SP-41).
// Bump a page's Date in the same commit that changes its content (template,
// texts, data). Shared files (_base.html, site.css, i18n.go labels) are left
// out on purpose: a site-wide nav or style tweak is not a content change.
// Keys are page paths, translations included.
var pageModified = map[string]pageMod{
	"/":                       {"2026-11-03", []string{"templates/index.html"}},
	"/wordlist":               {"2026-12-04", []string{"templates/wordlist.html", "wordlist.go"}},
	"/last-word":              {"2026-12-04", []string{"templates/last-word.html", "lastword.go"}},
	"/about":                  {"2026-12-01", []string{"templates/about.html"}},
	"/es/about":               {"2026-11-28", []string{"templates/about.es.html"}},
	"/pt/about":               {"2026-11-28", []string{"templates/about.pt.html"}},
	guideMemorizePath:         {guideMemorizeModified, []string{"templates/guide-memorize.html", "guide.go"}},
	"/es" + guideMemorizePath: {guideMemorizeModified, []string{"templates/guide-memorize.es.html"}},
	"/pt" + guideMemorizePath: {guideMemorizeModified, []string{"templates/guide-memorize.pt.html"}},
}
