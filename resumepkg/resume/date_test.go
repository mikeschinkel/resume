package resume

import (
	"errors"
	"testing"
)

func TestFormatRange(t *testing.T) {
	tests := []struct {
		start, end Date
		want       string
	}{
		{"2026-04", "", "Apr 2026 – present"},
		{"2024-08", "2024-10", "Aug 2024 – Oct 2024"},
		{"1994", "2006", "1994 – 2006"},
		{"2026-02-03", "2026-02-20", "Feb 2026"},
		{"", "1988", "1988"},
	}
	for _, tt := range tests {
		got, err := formatRange(tt.start, tt.end)
		if err != nil {
			t.Errorf("formatRange(%q, %q): %v", tt.start, tt.end, err)
		}
		if got != tt.want {
			t.Errorf("formatRange(%q, %q) = %q, want %q", tt.start, tt.end, got, tt.want)
		}
	}
	_, err := formatRange("April", "")
	if !errors.Is(err, ErrInvalidDate) {
		t.Errorf("error = %v, want %v", err, ErrInvalidDate)
	}
}

func TestSplitWork(t *testing.T) {
	recent, earlier, err := splitWork([]Work{
		{Name: "now", StartDate: "2007-01"},
		{Name: "new", EndDate: "2010-01"},
		{Name: "old", EndDate: "2009-12"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 2 || len(earlier) != 1 || earlier[0].Name != "old" {
		t.Errorf("recent = %v, earlier = %v", recent, earlier)
	}
}
