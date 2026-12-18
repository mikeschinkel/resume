package resume

import (
	"time"
)

// earlierCareerYear splits the work list: jobs that ended before it are shown
// in the short "Earlier career" section.
const earlierCareerYear = 2010

// Date is a JSON Resume date: a year, a year and month, or a full date. Empty
// means not given, which for an end date means current.
type Date string

// Time parses the date at its own precision.
func (d Date) Time() (t time.Time, err error) {
	switch len(d) {
	case len("2006"):
		t, err = time.Parse("2006", string(d))
	case len("2006-01"):
		t, err = time.Parse("2006-01", string(d))
	default:
		t, err = time.Parse("2006-01-02", string(d))
	}
	if err != nil {
		err = NewErr(ErrInvalidDate, "date", string(d), err)
	}
	return t, err
}

// Format shows the date as "Apr 2026", or as "1994" when only a year is given.
func (d Date) Format() (s string, err error) {
	var t time.Time

	if d == "" {
		goto end
	}
	t, err = d.Time()
	if err != nil {
		goto end
	}
	if len(d) == len("2006") {
		s = t.Format("2006")
		goto end
	}
	s = t.Format("Jan 2006")
end:
	return s, err
}

// formatRange shows "Aug 2024 – Oct 2024", with "present" for no end date.
func formatRange(start, end Date) (s string, err error) {
	var from, to string

	from, err = start.Format()
	if err != nil {
		goto end
	}
	to, err = end.Format()
	if err != nil {
		goto end
	}
	if to == "" {
		to = "present"
	}
	s = to
	if from == "" || from == to {
		goto end
	}
	s = from + " – " + to
end:
	return s, err
}

// isEarlier reports whether a job belongs in the "Earlier career" section.
func (w Work) isEarlier() (earlier bool, err error) {
	var t time.Time

	if w.EndDate == "" {
		goto end
	}
	t, err = w.EndDate.Time()
	if err != nil {
		goto end
	}
	earlier = t.Year() < earlierCareerYear
end:
	return earlier, err
}

// splitWork separates recent jobs from the earlier career, keeping file order.
func splitWork(jobs []Work) (recent, earlier []Work, err error) {
	var old bool

	for _, job := range jobs {
		old, err = job.isEarlier()
		if err != nil {
			goto end
		}
		if old {
			earlier = append(earlier, job)
			continue
		}
		recent = append(recent, job)
	}
end:
	return recent, earlier, err
}
