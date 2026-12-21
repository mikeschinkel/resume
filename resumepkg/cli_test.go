package resumepkg_test

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-cliutil/cliutiltest"
	_ "github.com/mikeschinkel/resume/resumepkg"
	"github.com/mikeschinkel/resume/resumepkg/resume"
)

const (
	realResume = "../resume.json"
	realFAQ    = "../FAQ.md"
	realPhoto  = "../photo.jpg"
)

func run(t *testing.T, words ...string) cliutiltest.Result {
	t.Helper()
	return cliutiltest.Run(t, cliutiltest.Args{
		CommandLine: words,
		Config:      resume.LoadConfig,
		Options:     resume.NewOptions,
		AppInfo:     resume.AppInfo(),
	})
}

func readFile(t *testing.T, elems ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(elems...))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func writeFile(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	err := os.WriteFile(path, []byte(text), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		json string
		want error
	}{
		{"minimal", `{"basics":{"name":"Ann"}}`, nil},
		{"bad date", `{"work":[{"name":"X","startDate":"2024-13"}]}`, resume.ErrInvalidResume},
		{"null end date", `{"work":[{"name":"X","endDate":null}]}`, resume.ErrInvalidResume},
		{"wrong type", `{"basics":{"name":7}}`, resume.ErrInvalidResume},
		{"not JSON", `{`, resume.ErrInvalidJSON},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(t, "validate", writeFile(t, "resume.json", tt.json))
			if !errors.Is(got.Err, tt.want) {
				t.Errorf("error = %v, want %v", got.Err, tt.want)
			}
		})
	}
}

func TestValidateMissingFile(t *testing.T) {
	got := run(t, "validate", filepath.Join(t.TempDir(), "none.json"))
	if !errors.Is(got.Err, resume.ErrReadingResume) {
		t.Errorf("error = %v, want %v", got.Err, resume.ErrReadingResume)
	}
}

// TestBuildRealResume builds the published résumé, so a broken resume.json or
// FAQ.md fails the tests and never reaches the site.
func TestBuildRealResume(t *testing.T) {
	out := t.TempDir()
	got := run(t, "build", "--no-pdf", "--faq", realFAQ, "--photo", realPhoto, "--out", out, realResume)
	if got.Err != nil {
		t.Fatal(got.Err)
	}
	page := readFile(t, out, "index.html")
	for _, want := range []string{
		`<h1>Mike Schinkel</h1>`,
		`href="faq/index.html"`,
		`<h2>Earlier career</h2>`,
		`<span>Apr 2026 –</span> <span>present</span>`,
		`<img src="photo.jpg"`,
		`<article class="job screen">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("index.html lacks %q", want)
		}
	}
	if strings.Contains(page, ".pdf\"") || strings.Contains(page, "download/") {
		t.Error("index.html links a PDF that --no-pdf did not build")
	}
	if strings.Contains(readFile(t, out, "faq", "index.html"), `href=""`) {
		t.Error("FAQ page has a link with no address")
	}
	if readFile(t, out, "resume.json") != readFile(t, realResume) {
		t.Error("published resume.json differs from the source")
	}
	readFile(t, out, "photo.jpg")
	for _, asset := range []string{"resume.css", "resume.js", "favicon.svg", "fonts/source-code-pro-normal-latin.woff2"} {
		readFile(t, out, "assets", asset)
	}
}

func TestBuildForSearchEngines(t *testing.T) {
	const site = "https://hire.mikeschinkel.com/"
	const description = `content="Résumé of Mike Schinkel, a Go developer who builds CLI tools and AI-assisted development workflows. Available for contract work."`
	out := t.TempDir()
	got := run(t, "build", "--no-pdf", "--faq", realFAQ, "--out", out, realResume)
	if got.Err != nil {
		t.Fatal(got.Err)
	}
	page := readFile(t, out, "index.html")
	for _, want := range []string{
		`<title>Mike Schinkel — Résumé</title>`,
		`<meta name="description" ` + description,
		`<meta property="og:description" ` + description,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("index.html lacks %q", want)
		}
	}

	_, block, _ := strings.Cut(page, `<script type="application/ld+json">`)
	block, _, _ = strings.Cut(block, "</script>")
	var person map[string]any
	err := json.Unmarshal([]byte(block), &person)
	if err != nil {
		t.Fatalf("JSON-LD: %v in %q", err, block)
	}
	want := map[string]any{
		"@context": "https://schema.org",
		"@type":    "Person",
		"name":     "Mike Schinkel",
		"jobTitle": "Go developer building CLI tools and AI-assisted development workflows",
		"url":      site,
		"sameAs":   []any{"https://github.com/mikeschinkel", "https://www.linkedin.com/in/mikeschinkel"},
	}
	if !reflect.DeepEqual(person, want) {
		t.Errorf("JSON-LD = %v, want %v", person, want)
	}

	var sitemap struct {
		Locs []string `xml:"url>loc"`
	}
	err = xml.Unmarshal([]byte(readFile(t, out, "sitemap.xml")), &sitemap)
	if err != nil {
		t.Fatal(err)
	}
	locs := []string{site, site + "faq/"}
	if !slices.Equal(sitemap.Locs, locs) {
		t.Errorf("sitemap lists %q, want %q", sitemap.Locs, locs)
	}
	robots := "User-agent: *\nAllow: /\n\nSitemap: " + site + "sitemap.xml\n"
	text := readFile(t, out, "robots.txt")
	if text != robots {
		t.Errorf("robots.txt = %q, want %q", text, robots)
	}
}

func TestBuildEscapesHTML(t *testing.T) {
	out := t.TempDir()
	src := writeFile(t, "resume.json", `{"basics":{"name":"<b>Ann</b>","summary":"1. <script>x</script> **bold** [a](javascript:x)"}}`)
	got := run(t, "build", "--no-pdf", "--out", out, src)
	if got.Err != nil {
		t.Fatal(got.Err)
	}
	page := readFile(t, out, "index.html")
	for _, bad := range []string{"<b>Ann", "<script>x", "javascript:x", "FAQ", "<ol>", "<img"} {
		if strings.Contains(page, bad) {
			t.Errorf("index.html contains %q", bad)
		}
	}
	if !strings.Contains(page, "<strong>bold</strong>") {
		t.Error("inline Markdown was not rendered")
	}
}

func TestBuildAnalytics(t *testing.T) {
	const beacon = "cloudflareinsights.com"
	for _, token := range []string{"", "abc123"} {
		out := t.TempDir()
		words := []string{"build", "--no-pdf", "--faq", realFAQ, "--out", out}
		if token != "" {
			words = append(words, "--analytics", token)
		}
		got := run(t, append(words, realResume)...)
		if got.Err != nil {
			t.Fatal(got.Err)
		}
		for _, page := range []string{"index.html", "faq/index.html"} {
			text := readFile(t, out, page)
			if strings.Contains(text, beacon) != (token != "") {
				t.Errorf("token %q: %s has the beacon = %v", token, page, token == "")
			}
			if token != "" && !strings.Contains(text, token) {
				t.Errorf("%s lacks the token", page)
			}
		}
	}
}

func TestBuildMissingChrome(t *testing.T) {
	got := run(t, "build", "--out", t.TempDir(), "--chrome", "no-such-chrome", realResume)
	if !errors.Is(got.Err, resume.ErrChromeNotFound) {
		t.Errorf("error = %v, want %v", got.Err, resume.ErrChromeNotFound)
	}
}
