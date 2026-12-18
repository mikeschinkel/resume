package resume

import (
	"errors"
	"testing"
)

func TestNewDateRange(t *testing.T) {
	tests := []struct {
		start, end Date
		want       DateRange
	}{
		{"2026-04", "", DateRange{"Apr 2026", "present"}},
		{"2024-08", "2024-10", DateRange{"Aug 2024", "Oct 2024"}},
		{"1994", "2006", DateRange{"1994", "2006"}},
		{"2026-02-03", "2026-02-20", DateRange{"", "Feb 2026"}},
		{"", "1988", DateRange{"", "1988"}},
	}
	for _, tt := range tests {
		got, err := newDateRange(tt.start, tt.end)
		if err != nil {
			t.Errorf("newDateRange(%q, %q): %v", tt.start, tt.end, err)
		}
		if got != tt.want {
			t.Errorf("newDateRange(%q, %q) = %q, want %q", tt.start, tt.end, got, tt.want)
		}
	}
	_, err := newDateRange("April", "")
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
