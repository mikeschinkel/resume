package resume

import (
	"cmp"
	"strings"

	"encoding/json"

	"github.com/mikeschinkel/go-dt"
)

// Resume is the part of a JSON Resume document the theme shows. The schema,
// not this type, decides what is valid.
type Resume struct {
	Basics       Basics        `json:"basics"`
	Objective    string        `json:"objective"`
	Work         []Work        `json:"work"`
	Projects     []Project     `json:"projects"`
	Skills       []Skill       `json:"skills"`
	Publications []Publication `json:"publications"`
	Volunteer    []Volunteer   `json:"volunteer"`
	Education    []Education   `json:"education"`
	Meta         Meta          `json:"meta"`
	Custom       Custom        `json:"custom"`
}

type Basics struct {
	Name     string    `json:"name"`
	Label    string    `json:"label"`
	Email    string    `json:"email"`
	URL      dt.URL    `json:"url"`
	Summary  string    `json:"summary"`
	Location Location  `json:"location"`
	Profiles []Profile `json:"profiles"`
}

// Custom is this app's corner of the schema's free-form "custom" object:
// {"resume": {"pdf": false}} keeps an entry on the web page but off the PDF, and
// {"resume": {"description": "..."}} at the top level describes the page to
// search engines.
type Custom struct {
	Resume struct {
		PDF         *bool  `json:"pdf"`
		Description string `json:"description"`
	} `json:"resume"`
}

// WebOnly reports whether the entry is left off the PDF.
func (c Custom) WebOnly() bool {
	return c.Resume.PDF != nil && !*c.Resume.PDF
}

// Description is the text search engines and link previews show for the page:
// the custom description, or the label when there is none.
func (r *Resume) Description() string {
	return cmp.Or(r.Custom.Resume.Description, r.Basics.Label)
}

// Location is a place. The schema also allows plain text for some sections,
// which lands in City.
type Location struct {
	City   string `json:"city"`
	Region string `json:"region"`
}

// UnmarshalJSON accepts the object form and the free-text form.
func (l *Location) UnmarshalJSON(data []byte) (err error) {
	type object Location
	if len(data) > 0 && data[0] == '"' {
		err = json.Unmarshal(data, &l.City)
		goto end
	}
	err = json.Unmarshal(data, (*object)(l))
end:
	return err
}

type Profile struct {
	Network  string `json:"network"`
	Username string `json:"username"`
	URL      dt.URL `json:"url"`
}

type Work struct {
	Name       string   `json:"name"`
	Position   string   `json:"position"`
	Type       string   `json:"type"`
	URL        dt.URL   `json:"url"`
	StartDate  Date     `json:"startDate"`
	EndDate    Date     `json:"endDate"`
	Summary    string   `json:"summary"`
	Highlights []string `json:"highlights"`
	Keywords   []string `json:"keywords"`
	Custom     Custom   `json:"custom"`
}

type Project struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	URL      dt.URL   `json:"url"`
	Summary  string   `json:"summary"`
	Keywords []string `json:"keywords"`
}

type Skill struct {
	Name     string   `json:"name"`
	Keywords []string `json:"keywords"`
}

type Publication struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Publisher   string `json:"publisher"`
	ReleaseDate Date   `json:"releaseDate"`
	URL         dt.URL `json:"url"`
	Summary     string `json:"summary"`
}

type Volunteer struct {
	Organization string   `json:"organization"`
	Position     string   `json:"position"`
	URL          dt.URL   `json:"url"`
	StartDate    Date     `json:"startDate"`
	EndDate      Date     `json:"endDate"`
	Summary      string   `json:"summary"`
	Highlights   []string `json:"highlights"`
	Custom       Custom   `json:"custom"`
}

type Education struct {
	Institution string `json:"institution"`
	URL         dt.URL `json:"url"`
	Area        string `json:"area"`
	StudyType   string `json:"studyType"`
	EndDate     Date   `json:"endDate"`
}

type Meta struct {
	Canonical    dt.URL `json:"canonical"`
	LastModified string `json:"lastModified"`
	Language     string `json:"language"`
}

// Updated shows when the resume last changed, such as "Dec 2026", or nothing
// when it does not say.
func (m Meta) Updated() (string, error) {
	day, _, _ := strings.Cut(m.LastModified, "T")
	return Date(day).Format()
}
