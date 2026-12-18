"""End-to-end browser tests for the Seed Poet website (dev tool).

    uv run --with playwright --with pypdf --with mnemonic python web/tools/e2e.py [base-url]

Default base-url: http://127.0.0.1:8080 (`go run ./cmd/seedpoet serve`). Chromium + Firefox;
E2E_BROWSERS=webkit (or a comma list) picks engines. WebKit (Safari's engine) needs Ubuntu: run
it in the official Playwright container or in CI.
Generated poems are checked with the reference BIP39 library (python-mnemonic). Downloaded
PDFs and offline files go to a temp dir that is deleted at the end: they hold real seeds.
"""
import csv
import hashlib
import io
import json
import os
import re
import shutil
import sys
import tempfile
from urllib.parse import urlparse

from mnemonic import Mnemonic
from playwright.sync_api import sync_playwright
from pypdf import PdfReader

BASE = (sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8080").rstrip("/")
ORIGIN = urlparse(BASE).netloc
M = Mnemonic("english")
CLOCK = "(function(){var n=Date.now.bind(Date);window.__off=0;Date.now=function(){return n()+window.__off;};})();"
failures = []


def check(cond, msg):
    print(("PASS " if cond else "FAIL ") + msg)
    if not cond:
        failures.append(msg)


def poem_words(page):
    return page.eval_on_selector_all("#numbered-list li", "els => els.map(e => e.textContent)")


def wait_poem(page, n):
    for _ in range(60):
        if len(poem_words(page)) == n:
            return poem_words(page)
        page.wait_for_timeout(100)
    return poem_words(page)


def test_ua(b):
    """The browser's own user agent plus a marker, so seedpoet.com's visit counter skips test runs."""
    pg = b.new_page()
    ua = pg.evaluate("navigator.userAgent")
    pg.close()
    return ua + " SeedPoetE2E"


def browser_suite(bt, tmp):
    name = bt.name
    b = bt.launch()
    ctx = b.new_context(accept_downloads=True, user_agent=test_ua(b))
    ctx.add_init_script(CLOCK)
    page = ctx.new_page()
    errors, foreign = [], []
    # Firefox logs this when the test navigates away while the service worker is still
    # answering an icon request (the page is gone, so the response has nowhere to go).
    # Users never see it; seen ~1 in 4 prod runs (2026-12-02). Ignored for icons only:
    # a failing script/style still fails the check, and the offline checks cover the cache.
    sw_abort = re.compile(r"Failed to load ‘" + re.escape(BASE) + r"/(favicon\.(svg|ico)|icons/[\w.-]+\.png)’\. "
                          r"A ServiceWorker intercepted the request and encountered an unexpected error\.")
    page.on("console", lambda m: m.type == "error"
            and not (name == "firefox" and sw_abort.search(m.text)) and errors.append(m.text))
    page.on("pageerror", lambda e: errors.append(str(e)))
    # WebKit reports the service worker script download (GET /sw.js, no body) as "fetch".
    page.on("request", lambda r: (urlparse(r.url).netloc not in (ORIGIN, "")
                                  or (r.resource_type in ("fetch", "xhr") and r.url != BASE + "/sw.js"))
            and foreign.append(r.method + " " + r.url))

    page.goto(BASE + "/")
    check(poem_words(page) == [] and page.is_visible("#placeholder"), f"{name}: / starts with no poem")
    for n in (12, 24):
        page.click(f"[data-generate='{n}']")
        words = wait_poem(page, n)
        check(len(words) == n and M.check(" ".join(words)), f"{name}: {n} words button writes a valid BIP39 poem")
    check(page.url.rstrip("/") == BASE, f"{name}: stays on one page ({page.url})")
    check(re.match(r"1[45]:\d\d$", page.inner_text("#timer-value")) is not None and page.is_visible("#timer"),
          f"{name}: timer counts from 15:00 ({page.inner_text('#timer-value')})")
    check("for your security" in page.inner_text("#timer").lower(), f"{name}: security note next to timer")
    check(page.is_visible(".chains") and "Bitcoin" in page.inner_text(".chains"), f"{name}: chain tags shown")

    # Pressing again makes a new poem; switching length works in place.
    first = poem_words(page)
    page.click("[data-generate='24']")
    page.wait_for_timeout(200)
    second = poem_words(page)
    check(second != first and M.check(" ".join(second)), f"{name}: pressing again makes a different valid poem")
    page.click("[data-generate='12']")
    w12 = wait_poem(page, 12)
    check(len(w12) == 12 and M.check(" ".join(w12)), f"{name}: switch to 12 works in place")

    # Old links and app shortcuts: /24 -> /?words=24 starts a poem, URL cleaned.
    page.goto(f"{BASE}/24")
    w = wait_poem(page, 24)
    check(len(w) == 24 and page.url.rstrip("/") == BASE, f"{name}: /24 redirect starts a 24-word poem ({page.url})")
    page.click("[data-generate='12']")
    w12 = wait_poem(page, 12)

    # PDF download with clickable links.
    with page.expect_download() as d:
        page.click("#pdf-btn")
    pdf_path = tmp + f"/{name}.pdf"
    d.value.save_as(pdf_path)
    reader = PdfReader(pdf_path)
    text = reader.pages[0].extract_text()
    uris = [a.get_object()["/A"]["/URI"] for a in reader.pages[0].get("/Annots", [])]
    check(all(w in text for w in w12) and f"12. {w12[-1]}" in text, f"{name}: PDF holds the poem and numbered words")
    check("https://oxisoft.io" in uris and "https://seedpoet.com" in uris, f"{name}: PDF links {uris}")
    check("hide the poem now" in page.text_content("#hide-btn").lower(), f"{name}: hide button nudges after PDF")

    page.click("#hide-btn")
    check(poem_words(page) == [] and not page.is_visible("#timer"), f"{name}: hide now wipes the poem")

    # Drill: an offline quiz on the poem, in memory only, wiped with the poem.
    page.click("[data-generate='12']")
    w12 = wait_poem(page, 12)
    page.click("#drill-btn")
    page.wait_for_timeout(150)

    def drill_fill(wrong=0):
        labels = page.eval_on_selector_all("#poem-lines input.drill-word", "els => els.map(e => e.getAttribute('aria-label'))")
        for n, lab in enumerate(labels):
            i, k = map(int, re.findall(r"\d+", lab))
            page.fill(f"#poem-lines input[aria-label='{lab}']", "nope" if n < wrong else w12[(i - 1) * 3 + k - 1].upper())
        return len(labels)

    attrs = page.eval_on_selector_all("#poem-lines input.drill-word",
                                      "els => els.map(e => e.autocomplete + e.spellcheck + e.getAttribute('autocapitalize'))")
    check(len(attrs) == 4 and set(attrs) == {"offfalsenone"}, f"{name}: drill round 1 hides 1 word per line, no autocomplete/spellcheck {attrs}")
    check(not page.is_visible("#copy-btn") and not page.is_visible("#pdf-btn") and not page.is_visible("#numbered"),
          f"{name}: drill hides copy, PDF and the numbered list")
    drill_fill()
    page.click("#check-btn")
    check("4 of 4 right" in page.inner_text("#poem-status"), f"{name}: drill grades a perfect round ({page.inner_text('#poem-status')})")
    page.click("#check-btn")
    page.wait_for_timeout(100)
    check(drill_fill(wrong=1) == 8, f"{name}: drill round 2 hides 2 words per line")
    page.click("#check-btn")
    bad = page.eval_on_selector_all("#poem-lines input.bad", "els => els.map(e => e.value)")
    check("7 of 8 right" in page.inner_text("#poem-status") and len(bad) == 1 and bad[0] in w12,
          f"{name}: drill marks the wrong word and shows the right one")
    page.click("#drill-btn")
    check(page.eval_on_selector_all("#poem-lines input", "e => e.length") == 0 and page.is_visible("#copy-btn")
          and all(wd in page.inner_text("#poem-lines") for wd in w12), f"{name}: Show poem leaves the drill")
    page.click("#drill-btn")
    page.fill("#poem-lines input.drill-word >> nth=0", "typed")
    page.click("#hide-btn")
    check(page.eval_on_selector("#poem-lines", "e => e.textContent + e.querySelectorAll('input').length") == "0"
          and not page.is_visible("#drill-btn") and not page.is_visible("#check-btn"), f"{name}: hide now wipes the drill")
    page.click("[data-generate='12']")
    wait_poem(page, 12)
    page.click("#drill-btn")
    page.evaluate("window.__off = 15*60*1000 + 1000")
    page.wait_for_timeout(1300)
    page.evaluate("window.__off = 0")
    check(page.eval_on_selector("#poem-lines", "e => e.textContent + e.querySelectorAll('input').length") == "0",
          f"{name}: drill wiped after 15 min")
    check(page.evaluate("localStorage.length + sessionStorage.length") == 0 and page.url.rstrip("/") == BASE,
          f"{name}: drill keeps nothing in storage or the URL")

    # Back never shows an old poem.
    page.goto(f"{BASE}/")
    page.click("[data-generate='24']")
    old = wait_poem(page, 24)
    page.click(".site-nav a[href$='/about']")
    page.wait_for_load_state()
    page.go_back()
    page.wait_for_timeout(800)
    check(poem_words(page) != old, f"{name}: Back does not bring back the old poem")

    # Expiry after 15 minutes.
    page.goto(f"{BASE}/")
    page.click("[data-generate='12']")
    wait_poem(page, 12)
    page.evaluate("window.__off = 14*60*1000")
    page.wait_for_timeout(1300)
    check(len(poem_words(page)) == 12, f"{name}: still shown at 14 min")
    page.evaluate("window.__off = 15*60*1000 + 1000")
    page.wait_for_timeout(1300)
    check(poem_words(page) == [] and page.eval_on_selector("#poem-lines", "e => e.textContent") == "",
          f"{name}: wiped after 15 min")

    # Strength popover.
    page.goto(BASE + "/")
    page.click(".strength-btn")
    page.wait_for_timeout(200)
    vis = page.is_visible("#strength-info")
    page.click("#strength-info .btn")
    page.wait_for_timeout(200)
    check(vis and not page.is_visible("#strength-info"), f"{name}: strength popup opens and closes")

    # /last-word: every valid final word, computed on the page; input never leaves it.
    for n in (12, 24):
        first = M.generate(128 if n == 12 else 256).split()[:-1]
        want = [w for w in M.wordlist if M.check(" ".join(first + [w]))]
        page.goto(BASE + "/last-word")
        attrs = page.eval_on_selector("#lw-input", "e => [e.getAttribute('autocomplete'), e.spellcheck, e.getAttribute('autocapitalize'), e.name, e.form]")
        check(attrs == ["off", False, "off", "", None], f"{name}: /last-word input has no autocomplete/spellcheck, no name, no form ({attrs})")
        page.fill("#lw-input", " ".join(first).upper())
        page.click("#lw-run")
        got = page.eval_on_selector_all("#lw-list li", "els => els.map(e => e.textContent.trim().split(/\\s+/))")
        check([g[1] for g in got] == want and len(want) == (128 if n == 12 else 8)
              and all(g[0] == str(M.wordlist.index(g[1]) + 1) for g in got),
              f"{name}: /last-word lists the {len(want)} valid last words for {n - 1} words, numbered ({len(got)})")
        check(page.url == BASE + "/last-word", f"{name}: /last-word input not in the URL ({page.url})")
        check(page.evaluate("localStorage.length + sessionStorage.length") == 0, f"{name}: /last-word stores nothing")
    page.evaluate("window.__off = (window.__off || 0) + 15*60*1000 + 1000")
    page.wait_for_timeout(1300)
    check(page.input_value("#lw-input") == "" and page.locator("#lw-list li").count() == 0,
          f"{name}: /last-word wiped after 15 min")
    page.fill("#lw-input", " ".join(first[:5]))
    page.click("#lw-run")
    check("You entered 5" in page.text_content("#lw-status"), f"{name}: /last-word rejects a wrong word count")
    page.fill("#lw-input", " ".join(first[:22] + ["notaword"]))
    page.click("#lw-run")
    check("not" in page.text_content("#lw-status") and page.locator("#lw-list li").count() == 0,
          f"{name}: /last-word rejects a word off the list")
    page.fill("#lw-input", " ".join(first))
    page.click("#lw-run")
    page.click("#lw-clear")
    check(page.input_value("#lw-input") == "" and page.locator("#lw-list li").count() == 0, f"{name}: /last-word Clear now wipes")
    page.fill("#lw-input", " ".join(first))
    page.goto(BASE + "/about")
    page.go_back()
    page.wait_for_timeout(300)
    check(page.input_value("#lw-input") == "", f"{name}: /last-word input gone after leaving and coming back")

    # SP-37: /wordlist "Find a word": number / 4-letter code / word -> word, looked up in the page.
    page.goto(BASE + "/wordlist")
    page.wait_for_load_state("networkidle")
    attrs = page.eval_on_selector("#wf-input", "e => [e.getAttribute('autocomplete'), e.spellcheck, e.getAttribute('autocapitalize'), e.name, e.form]")
    check(page.is_visible("#find") and attrs == ["off", False, "off", "", None],
          f"{name}: /wordlist find box shown, input without autocomplete/spellcheck/name/form ({attrs})")
    reqs = []

    def on_req(r):
        reqs.append(r)

    page.on("request", on_req)

    def find(q):
        page.fill("#wf-input", q)
        page.click("#wf-run")
        return page.text_content("#wf-word") if page.is_visible("#wf-result") else None

    got = {q: find(q) for q in ("1", "2048", "zoo", "aban", "ABIL", "zebra", "abandxx", "00000000000", "11111111111", "01111100111")}
    check(got == {"1": "abandon", "2048": "zoo", "zoo": "zoo", "aban": "abandon", "ABIL": "ability",
                  "zebra": "zebra", "abandxx": "abandon", "00000000000": "abandon", "11111111111": "zoo",
                  "01111100111": M.wordlist[999]}, f"{name}: /wordlist find: number, code, word, 11-bit binary lookups ({got})")
    find("01111100111")
    info = page.text_content("#wf-info")
    check("number 1000 of 2048" in info and "binary 01111100111" in info and "11-bit binary" in info,
          f"{name}: /wordlist find by binary shows number + binary ({info!r})")
    find("1000")
    info = page.text_content("#wf-info")
    hit = page.eval_on_selector_all("ol.word-index li.hit", "els => els.map(e => e.textContent.trim())")
    check("number 1000 of 2048" in info and "index 999" in info and "binary 01111100111" in info
          and hit == ["1000 " + M.wordlist[999] + " 01111100111"],
          f"{name}: /wordlist find shows number + index + code and highlights the row ({info!r}, {hit})")
    page.check("#wf-zero")
    check(find("0") == "abandon" and find("2047") == "zoo" and find("2048") is None,
          f"{name}: /wordlist find counts from 0 when ticked")
    page.uncheck("#wf-zero")
    for bad in ("0", "2049", "qqqq", "abandon ability", "12ab", "1111111111111"):
        check(find(bad) is None and "expired" in page.get_attribute("#wf-status", "class")
              and page.locator("ol.word-index li.hit").count() == 0, f"{name}: /wordlist find rejects {bad!r}")
    find("zoo")
    page.click("#wf-show")
    check(page.eval_on_selector("ol.word-index li.hit", "e => { var r = e.getBoundingClientRect(); return r.top >= 0 && r.bottom <= innerHeight; }"),
          f"{name}: /wordlist Show it in the list scrolls to the row")
    check(page.url == BASE + "/wordlist" and page.evaluate("localStorage.length + sessionStorage.length") == 0 and not reqs,
          f"{name}: /wordlist find: nothing in the URL or storage, no request ({[r.url for r in reqs]})")
    page.remove_listener("request", on_req)
    page.click("#wf-clear")
    check(page.input_value("#wf-input") == "" and not page.is_visible("#wf-result")
          and page.locator("ol.word-index li.hit").count() == 0, f"{name}: /wordlist find Clear now wipes")
    find("2048")
    page.evaluate("window.__off = (window.__off || 0) + 15*60*1000 + 1000")
    page.wait_for_timeout(1300)
    check(page.input_value("#wf-input") == "" and not page.is_visible("#wf-result"), f"{name}: /wordlist find wiped after 15 min")
    find("2048")
    page.goto(BASE + "/about")
    page.go_back()
    page.wait_for_timeout(300)
    check(page.input_value("#wf-input") == "" and page.locator("ol.word-index li.hit").count() == 0,
          f"{name}: /wordlist find empty after leaving and coming back")
    page.evaluate("window.__off = 0")

    check(not errors, f"{name}: no console/CSP errors {errors}")
    check(not foreign, f"{name}: no fetch/xhr or third-party requests {foreign}")

    # Desktop: the whole generator with a 24-word poem fits one screen, no scrolling.
    for vw, vh in ((1366, 660), (1280, 720), (1920, 950)):
        pg = ctx.new_page()
        pg.set_viewport_size({"width": vw, "height": vh})
        pg.goto(BASE + "/")
        pg.click("[data-generate='24']")
        wait_poem(pg, 24)
        over = pg.evaluate("document.documentElement.scrollHeight - window.innerHeight")
        check(over <= 0, f"{name}: 24-word poem page fits {vw}x{vh} without scrolling (over {over})")
        pg.click("#drill-btn")
        ws = poem_words(pg)
        for _ in range(2):  # two perfect rounds: round 3 makes every word an input
            pg.eval_on_selector_all("#poem-lines input.drill-word",
                                    "(els, ws) => els.forEach(e => { var n = e.getAttribute('aria-label').match(/\\d+/g); e.value = ws[(n[0] - 1) * 3 + (n[1] - 1)]; })", ws)
            pg.click("#check-btn")
            pg.click("#check-btn")
        check(pg.eval_on_selector_all("#poem-lines input.drill-word", "e => e.length") == 24, f"{name}: drill round 3 hides every word")
        over = pg.evaluate("document.documentElement.scrollHeight - window.innerHeight")
        check(over <= 0, f"{name}: drill on a 24-word poem fits {vw}x{vh} (over {over})")
        pg.close()

    # Small screens: no horizontal scrolling.
    for w in (320, 360, 412):
        pg = ctx.new_page()
        pg.set_viewport_size({"width": w, "height": 740})
        for path in ("/", "/about", "/wordlist", "/last-word", "/guide/memorize-seed-phrase", "/es/about", "/pt/guide/memorize-seed-phrase"):
            pg.goto(BASE + path)
            pg.wait_for_timeout(300)
            over = pg.evaluate("document.documentElement.scrollWidth - window.innerWidth")
            check(over <= 0, f"{name}: {path} fits {w}px (overflow {over})")
        pg.close()

    # /wordlist: the whole BIP39 list, every word once, no script needed.
    pg = ctx.new_page()
    pg.goto(BASE + "/wordlist")
    listed = pg.eval_on_selector_all("ul.words li", "els => els.map(e => e.textContent.trim())")
    check(len(listed) == 2048 and len(set(listed)) == 2048 and set(listed) == set(M.wordlist),
          f"{name}: /wordlist lists 2048 unique BIP39 words ({len(listed)}, {len(set(listed))} unique)")
    check(pg.get_attribute("link[rel=canonical]", "href") == "https://seedpoet.com/wordlist", f"{name}: /wordlist canonical")
    ordered = pg.eval_on_selector_all("ol.word-index li", "els => els.map(e => e.textContent.trim().split(/\\s+/))")
    check(ordered == [[str(i + 1), w, format(i, "011b")] for i, w in enumerate(M.wordlist)],
          f"{name}: /wordlist numbered list = official order 1..2048 with 11-bit binary ({len(ordered)})")
    ends = pg.eval_on_selector_all("ol.word-index li .bin", "els => [els[0].textContent, els[els.length - 1].textContent, els.length, getComputedStyle(els[0]).display]")
    check(ends == ["00000000000", "11111111111", 2048, "block"] and pg.is_visible("#binary"),
          f"{name}: /wordlist binary shown for abandon/zoo + #binary section ({ends})")
    vp = pg.viewport_size
    for width in (1366, 390):
        pg.set_viewport_size({"width": width, "height": 800})
        bad = pg.evaluate("""(() => { let bad = 0; document.querySelectorAll('ol.word-index li').forEach(li => {
            const a = li.getBoundingClientRect(), s = li.querySelector('.bin').getBoundingClientRect(), c = li.querySelector('.c').getBoundingClientRect();
            if (Math.abs(s.right - a.right) > 1 || s.left < c.right || s.top < a.top - 1 || s.bottom > a.bottom + 1) bad++; }); return bad; })()""")
        check(bad == 0, f"{name}: /wordlist binary sits at the right of its own row at {width}px ({bad} rows off)")
    pg.set_viewport_size(vp)
    codes = pg.eval_on_selector_all("ol.word-index li b.c", "els => els.map(e => e.textContent)")
    check(codes == [w[:4] for w in M.wordlist] and len(set(codes)) == 2048,
          f"{name}: /wordlist marks each word's unique 4-letter code ({len(codes)}, {len(set(codes))} unique)")
    # SP-38: downloads (official english.txt byte for byte, JSON, CSV), hash shown on the page.
    sha = "2f5eed53a4727b4bf8880d8f3f199efc90e58503646d9ff8eff3a2ed3b24dbda"
    hrefs = pg.eval_on_selector_all("#download ~ ul.downloads a", "els => els.map(e => [e.getAttribute('href'), e.getAttribute('download')])")
    check(hrefs == [["/bip39-english.txt", "english.txt"], ["/bip39-english.json", "bip39-english.json"],
                    ["/bip39-english.csv", "bip39-english.csv"]] and pg.text_content("code.sha") == sha,
          f"{name}: /wordlist download links + official SHA-256 shown ({hrefs})")
    got = {}
    for f in ("txt", "json", "csv"):
        r = ctx.request.get(BASE + "/bip39-english." + f)
        got[f] = (r.status, r.headers.get("content-type", ""), r.body())
    words = got["txt"][2].decode().split("\n")
    check(got["txt"][0] == 200 and got["txt"][1].startswith("text/plain") and hashlib.sha256(got["txt"][2]).hexdigest() == sha
          and words[:-1] == M.wordlist and words[-1] == "",
          f"{name}: /bip39-english.txt = official list, sha256 matches ({got['txt'][:2]})")
    check(got["json"][0] == 200 and got["json"][1].startswith("application/json") and json.loads(got["json"][2]) == M.wordlist,
          f"{name}: /bip39-english.json = 2048 words in order ({got['json'][:2]})")
    rows = list(csv.reader(io.StringIO(got["csv"][2].decode())))
    check(got["csv"][0] == 200 and got["csv"][1].split(";")[0] in ("text/csv", "application/octet-stream")
          and rows[0] == ["number", "index", "word", "code4", "binary11"]
          and rows[1:] == [[str(i + 1), str(i), w, w[:4], format(i, "011b")] for i, w in enumerate(M.wordlist)],
          f"{name}: /bip39-english.csv = 2048 rows number,index,word,code4,binary11 ({got['csv'][:2]}, {len(rows)} rows)")
    with pg.expect_download() as dl:
        pg.click("ul.downloads a[download='english.txt']")
    d = dl.value
    dpath = d.path()
    check(d.suggested_filename == "english.txt" and dpath and hashlib.sha256(open(dpath, "rb").read()).hexdigest() == sha,
          f"{name}: /wordlist english.txt download saves as english.txt with the official hash ({d.suggested_filename})")
    # SP-35: Print button (script) + print stylesheet keeping only the numbered list.
    check(pg.is_visible("#print-list"), f"{name}: /wordlist Print button shown")
    pg.evaluate("window.print = () => { document.documentElement.dataset.printed = '1' }")
    pg.click("#print-list")
    check(pg.get_attribute("html", "data-printed") == "1", f"{name}: /wordlist Print button calls window.print")
    pg.emulate_media(media="print")
    check(pg.is_visible("ol.word-index") and pg.is_visible(".print-head") and pg.is_visible(".print-foot")
          and not pg.is_visible("#rhymes") and not pg.is_visible(".word-groups") and not pg.is_visible(".site-header")
          and not pg.is_visible("#print-list") and not pg.is_visible("h1"),
          f"{name}: /wordlist print media shows only the numbered list + header/credit")
    check(pg.eval_on_selector("ol.word-index", "e => getComputedStyle(e).columnCount") == "4",
          f"{name}: /wordlist prints in 4 columns")
    check(not pg.is_visible("ol.word-index li .bin"), f"{name}: /wordlist print hides the binary column")
    pg.emulate_media(media="screen")
    check(pg.evaluate("document.getAnimations().length") == 0, f"{name}: /wordlist no animations")
    pg.close()

    # Memorize guide: static page, canonical, cites the counter-view, linked from the footer.
    pg = ctx.new_page()
    pg.goto(BASE + "/guide/memorize-seed-phrase")
    check(pg.get_attribute("link[rel=canonical]", "href") == "https://seedpoet.com/guide/memorize-seed-phrase",
          f"{name}: guide canonical")
    check(pg.eval_on_selector("h1", "e => e.textContent").startswith("How to memorize a seed phrase"), f"{name}: guide h1")
    check(pg.locator("#when-not").count() == 1 and pg.locator("a[href*='36_Vasek.pdf']").count() == 1,
          f"{name}: guide has the counter-view with sources")
    check(pg.locator(".site-footer nav[aria-label=Footer] a[href='/guide/memorize-seed-phrase']").count() == 1, f"{name}: guide in footer")
    # SP-40: what-is section, common questions, Article + BreadcrumbList JSON-LD that parses.
    check(pg.locator("main h2#what").count() == 1 and pg.locator("main h2#faq").count() == 1
          and pg.locator("main .faq h3").count() >= 4, f"{name}: guide has what-is and common questions")
    # SP-47: backup-test section links the word list and the last-word page; no input on the guide.
    check(pg.locator("main h2#test").count() == 1 and pg.locator("main #faq-check").count() == 1
          and pg.locator("main ol a[href='/wordlist']").count() >= 1 and pg.locator("main ol a[href='/last-word']").count() >= 1
          and pg.locator("main input, main textarea").count() == 0, f"{name}: guide has the backup-test section, no input")
    ld = json.loads(pg.eval_on_selector("script[type='application/ld+json']", "e => e.textContent"))
    ld_types = {n.get("@type") for n in ld.get("@graph", [])}
    art = next((n for n in ld.get("@graph", []) if n.get("@type") == "Article"), {})
    check({"Article", "BreadcrumbList"} <= ld_types and art.get("dateModified") and art.get("datePublished"),
          f"{name}: guide JSON-LD parses with Article (dates) + BreadcrumbList")
    for src in ("/wordlist", "/last-word"):
        p2 = ctx.new_page()
        p2.goto(BASE + src)
        check(p2.locator("main a[href='/guide/memorize-seed-phrase']").count() >= 1, f"{name}: {src} links to the guide in the body")
        p2.close()
    # Translations (SP-24): language links in the footer lead to the Spanish and Portuguese versions.
    pg.click(".site-footer .langs a[hreflang=es]")
    pg.wait_for_load_state()
    check(pg.url.endswith("/es/guide/memorize-seed-phrase") and pg.get_attribute("html", "lang") == "es",
          f"{name}: footer link opens the Spanish guide")
    check(pg.eval_on_selector("h1", "e => e.textContent").startswith("Cómo memorizar"), f"{name}: Spanish guide h1")
    pg.goto(BASE + "/pt/about")
    check(pg.get_attribute("html", "lang") == "pt-BR" and pg.locator("link[hreflang=x-default][href='https://seedpoet.com/about']").count() == 1,
          f"{name}: Portuguese about with hreflang x-default")
    check(pg.locator(".site-nav a[aria-current=page][href='/pt/about']").count() == 1, f"{name}: pt nav stays in Portuguese")
    pg.close()
    ctx.close()

    # Without JavaScript: server fallback.
    ctx = b.new_context(java_script_enabled=False, user_agent=test_ua(b))
    page = ctx.new_page()
    page.goto(f"{BASE}/")
    check(poem_words(page) == [], f"{name} noJS: GET page has no poem")
    page.click("button[formaction='/nojs/24']")
    page.wait_for_load_state()
    words = poem_words(page)
    check(len(words) == 24 and M.check(" ".join(words)), f"{name} noJS: server poem is valid")
    check(page.get_attribute("meta[http-equiv=refresh]", "content") == "900;url=/expired", f"{name} noJS: 15-min refresh")
    check(page.get_attribute("#hide-btn", "href") == "/expired", f"{name} noJS: hide link")
    ctx.close()
    b.close()


def chromium_extras(p, tmp):
    b = p.chromium.launch()
    ctx = b.new_context(accept_downloads=True, user_agent=test_ua(b))
    page = ctx.new_page()

    # Offline single file, opened from disk.
    page.goto(BASE + "/")
    with page.expect_download() as d:
        page.click("a[href='/seedpoet-offline.html'][download]:visible")
    off = tmp + "/seedpoet-offline.html"
    d.value.save_as(off)
    errs = []
    pg = ctx.new_page()
    pg.on("pageerror", lambda e: errs.append(str(e)))
    pg.goto("file://" + off)
    pg.click("[data-generate='24']")
    words = wait_poem(pg, 24)
    check(len(words) == 24 and M.check(" ".join(words)) and not errs, f"offline file: valid poem from disk {errs}")
    pg.close()

    # SP-35: printed /wordlist = 2048 numbered entries on <= 8 A4 pages, nothing else from the page.
    page.goto(BASE + "/wordlist")
    pdf_path = tmp + "/wordlist.pdf"
    page.pdf(path=pdf_path, format="A4")
    rd = PdfReader(pdf_path)
    flat = re.sub(r"\s+", "", "".join(pp.extract_text() for pp in rd.pages))
    hits = sum(f"{i + 1}{w}" in flat for i, w in enumerate(M.wordlist))
    check(hits == 2048 and len(rd.pages) <= 8 and "Rhymegroups" not in flat and "OxiSoft" in flat,
          f"/wordlist PDF: {hits}/2048 numbered words on {len(rd.pages)} A4 pages, credit kept")
    os.remove(pdf_path)

    # PWA: installable, service worker, works offline.
    if BASE.startswith("https://") or "localhost" in BASE:
        page.goto(BASE + "/")
        page.wait_for_timeout(1500)
        cdp = ctx.new_cdp_session(page)
        inst = cdp.send("Page.getInstallabilityErrors")["installabilityErrors"]
        check(inst == [], f"PWA installable {inst}")
        page.reload()
        page.wait_for_timeout(1000)
        check(page.evaluate("!!navigator.serviceWorker.controller"), "service worker controls the page")
        ctx.set_offline(True)
        page.goto(BASE + "/")
        page.click("[data-generate='24']")
        words = wait_poem(page, 24)
        check(len(words) == 24 and M.check(" ".join(words)), "works offline after first visit")
        ctx.set_offline(False)
    else:
        print("SKIP PWA checks (needs https or localhost)")
    b.close()


def main():
    tmp = tempfile.mkdtemp(prefix="seedpoet-e2e-")
    try:
        with sync_playwright() as p:
            names = [n.strip() for n in os.environ.get("E2E_BROWSERS", "chromium,firefox").split(",") if n.strip()]
            for name in names:
                browser_suite(getattr(p, name), tmp)
            if "chromium" in names:
                chromium_extras(p, tmp)
    finally:
        shutil.rmtree(tmp, ignore_errors=True)
    print("ALL OK" if not failures else f"{len(failures)} FAILED")
    sys.exit(1 if failures else 0)


if __name__ == "__main__":
    main()
