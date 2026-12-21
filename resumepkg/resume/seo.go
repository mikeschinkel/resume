package resume

import (
	"encoding/json"
	"encoding/xml"
	"html/template"
	"slices"
	"time"

	"github.com/mikeschinkel/go-dt"
)

const (
	sitemapFile = dt.Filename("sitemap.xml")
	robotsFile  = dt.Filename("robots.txt")

	sitemapNamespace = "http://www.sitemaps.org/schemas/sitemap/0.9"
)

// sameAsNetworks are the profiles that identify the person to search engines.
var sameAsNetworks = []string{"GitHub", "LinkedIn"}

// person is a schema.org Person. It leaves out the phone number, email and
// address on purpose.
type person struct {
	Context  string   `json:"@context"`
	Type     string   `json:"@type"`
	Name     string   `json:"name"`
	JobTitle string   `json:"jobTitle,omitempty"`
	URL      dt.URL   `json:"url,omitempty"`
	SameAs   []dt.URL `json:"sameAs,omitempty"`
}

// personJSON describes the person as JSON-LD for search engines. json.Marshal
// escapes <, > and &, so the result is safe inside a script element.
func personJSON(b Basics) (js template.JS, err error) {
	var data []byte

	p := person{
		Context:  "https://schema.org",
		Type:     "Person",
		Name:     b.Name,
		JobTitle: b.Label,
		URL:      b.URL,
	}
	for _, profile := range b.Profiles {
		if profile.URL == "" || !slices.Contains(sameAsNetworks, profile.Network) {
			continue
		}
		p.SameAs = append(p.SameAs, profile.URL)
	}
	data, err = json.MarshalIndent(p, "", "  ")
	if err != nil {
		err = NewErr(ErrMarshalingJSONLD, err)
		goto end
	}
	js = template.JS(data)
end:
	return js, err
}

type sitemapURL struct {
	Loc     dt.URL `xml:"loc"`
	LastMod string `xml:"lastmod"`
}

type sitemap struct {
	XMLName xml.Name     `xml:"urlset"`
	XMLNS   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

// writeSitemap writes sitemap.xml, listing the pages as changed on the build
// date, and the robots.txt that points to it.
func writeSitemap(out dt.DirPath, site dt.URL, pages []dt.URL, built time.Time) (err error) {
	var data []byte
	var robots string

	s := sitemap{XMLNS: sitemapNamespace}
	for _, page := range pages {
		s.URLs = append(s.URLs, sitemapURL{
			Loc:     page,
			LastMod: built.UTC().Format(time.DateOnly),
		})
	}
	data, err = xml.MarshalIndent(s, "", "  ")
	if err != nil {
		err = NewErr(ErrMarshalingSitemap, err)
		goto end
	}
	data = append([]byte(xml.Header), data...)
	err = writeFile(dt.FilepathJoin(out, sitemapFile), append(data, '\n'))
	if err != nil {
		goto end
	}
	robots = "User-agent: *\nAllow: /\n\nSitemap: " + string(site) + string(sitemapFile) + "\n"
	err = writeFile(dt.FilepathJoin(out, robotsFile), []byte(robots))
end:
	return err
}
