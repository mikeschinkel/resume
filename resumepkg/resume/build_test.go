package resume

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
)

func TestPDFName(t *testing.T) {
	tests := []struct {
		name string
		want dt.Filename
	}{
		{"Mike Schinkel", "Mike-Schinkel-Resume.pdf"},
		{" José  O'Neil, Jr. ", "José-O-Neil-Jr-Resume.pdf"},
		{"../a/b", "a-b-Resume.pdf"},
		{"", "Resume.pdf"},
	}
	for _, tt := range tests {
		got := pdfName(tt.name)
		if got != tt.want {
			t.Errorf("pdfName(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestMetaUpdated(t *testing.T) {
	tests := []struct {
		modified string
		want     string
	}{
		{"2026-12-18T00:00:00", "Dec 2026"},
		{"2026-12-18", "Dec 2026"},
		{"", ""},
	}
	for _, tt := range tests {
		got, err := Meta{LastModified: tt.modified}.Updated()
		if err != nil {
			t.Errorf("Updated(%q): %v", tt.modified, err)
		}
		if got != tt.want {
			t.Errorf("Updated(%q) = %q, want %q", tt.modified, got, tt.want)
		}
	}
}
