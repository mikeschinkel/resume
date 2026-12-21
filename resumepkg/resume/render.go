package resume

import (
	"embed"
	"html/template"
	"io"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

//go:embed theme
var themeFS embed.FS

const (
	themeDir  = "theme"
	assetsDir = "assets"
)

// printItems is how many highlights of a job, and how many projects, the PDF
// shows. The web page shows them all, so put the strongest first.
const printItems = 4

// PageName names a page template in the theme.
type PageName string

const (
	ResumePage PageName = "resume.html"
	FAQPage    PageName = "faq.html"
	// DownloadPage leads on to the PDF, so that analytics can count requests.
	DownloadPage PageName = "download.html"
)

// Page is what every page template gets.
type Page struct {
	Title       string
	Description string
	Canonical   dt.URL
	// Root leads from this page to the site's root: "" or "../". Links are
	// relative so the pages also work from disk, which is how the PDF is printed.
	Root    string
	PDF     dt.Filename // File name of the PDF, or empty for none.
	Photo   string      // File name of the photo, or empty for none.
	HasFAQ  bool
	Resume  *Resume
	Recent  []Work
	Earlier []Work
	Body    template.HTML
	// Person is JSON-LD that describes the person, or empty for none.
	Person template.JS
	// Analytics is a Cloudflare Web Analytics site token, or empty for none.
	Analytics string
}

// Renderer writes one page. It is an interface so another template language
// can replace html/template.
type Renderer interface {
	Render(w io.Writer, name PageName, page Page) error
}

var _ Renderer = (*HTMLRenderer)(nil)

// HTMLRenderer renders the embedded theme with html/template.
type HTMLRenderer struct {
	pages map[PageName]*template.Template
}

// NewHTMLRenderer parses the embedded theme.
func NewHTMLRenderer() (r *HTMLRenderer, err error) {
	var t *template.Template

	r = &HTMLRenderer{pages: make(map[PageName]*template.Template)}
	for _, name := range []PageName{ResumePage, FAQPage, DownloadPage} {
		t, err = template.New(string(name)).Funcs(funcs()).ParseFS(themeFS, themeDir+"/base.html", themeDir+"/"+string(name))
		if err != nil {
			err = NewErr(ErrParsingTemplates, "page", string(name), err)
			goto end
		}
		r.pages[name] = t
	}
end:
	return r, err
}

// Render writes one page.
func (r *HTMLRenderer) Render(w io.Writer, name PageName, page Page) (err error) {
	t, ok := r.pages[name]
	if !ok {
		err = NewErr(ErrRenderingPage, "page", string(name))
		goto end
	}
	err = t.ExecuteTemplate(w, "base.html", page)
	if err != nil {
		err = NewErr(ErrRenderingPage, "page", string(name), err)
	}
end:
	return err
}

func funcs() template.FuncMap {
	return template.FuncMap{
		"md":    inlineMarkdown,
		"dates": newDateRange,
		"date":  Date.Format,
		"join":  strings.Join,
		"bare":  bareURL,

		"webOnly":    func(index int) bool { return index >= printItems },
		"hasWebOnly": func(count int) bool { return count > printItems },
	}
}

// bareURL shortens an address for display: no scheme, "www." or final slash.
func bareURL(u dt.URL) (s string) {
	s = string(u)
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "www.")
	return strings.TrimSuffix(s, "/")
}
