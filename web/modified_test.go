package web

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Every sitemap page has a valid lastmod, not in the future and not before
// the v2 site existed; the guide's lastmod is its Article dateModified.
func TestPageModified(t *testing.T) {
	today := time.Now().UTC().Format(time.DateOnly)
	seen := 0
	for _, p := range Pages() {
		if !p.InSitemap {
			continue
		}
		seen++
		d, err := time.Parse(time.DateOnly, p.Modified)
		if err != nil {
			t.Errorf("%s: lastmod %q is not YYYY-MM-DD", p.Path, p.Modified)
			continue
		}
		if p.Modified > today {
			t.Errorf("%s: lastmod %s is in the future", p.Path, p.Modified)
		}
		if d.Before(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)) {
			t.Errorf("%s: lastmod %s is older than the v2 site", p.Path, p.Modified)
		}
		if strings.HasSuffix(p.Path, guideMemorizePath) && p.Modified != guideMemorizeModified {
			t.Errorf("%s: lastmod %s != guideMemorizeModified %s", p.Path, p.Modified, guideMemorizeModified)
		}
	}
	if seen != len(pageModified) {
		t.Errorf("%d sitemap pages but %d entries in pageModified: keep them in step", seen, len(pageModified))
	}
}

// A source changed in a commit after its page's date means someone forgot to
// bump the date. Needs full git history; skipped in shallow clones.
func TestPageModifiedSources(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	out, err := exec.Command("git", "rev-parse", "--is-shallow-repository").Output()
	if err != nil || strings.TrimSpace(string(out)) != "false" {
		t.Skip("not a full git checkout")
	}
	for path, m := range pageModified {
		for _, src := range m.Sources {
			if _, err := os.Stat(src); err != nil {
				t.Errorf("%s: source %s: %v", path, src, err)
				continue
			}
			out, err := exec.Command("git", "log", "-1", "--format=%cs", "--", src).Output()
			if err != nil {
				t.Fatalf("git log %s: %v", src, err)
			}
			if c := strings.TrimSpace(string(out)); c > m.Date {
				t.Errorf("%s changed on %s but %s lastmod is %s: bump it in modified.go", src, c, path, m.Date)
			}
		}
	}
}
