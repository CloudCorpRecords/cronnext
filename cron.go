// Package main implements cronnext: a cron expression parser, next-run
// calculator, and plain-English explainer. Standard library only.
package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Schedule is a parsed cron expression. Each field is a set of allowed
// values. domRestricted/dowRestricted record whether the day-of-month /
// day-of-week fields were written as something other than "*"; standard
// cron OR semantics apply when both are restricted.
type Schedule struct {
	Minute        map[int]bool
	Hour          map[int]bool
	DayOfMonth    map[int]bool
	Month         map[int]bool
	DayOfWeek     map[int]bool // 0 = Sunday .. 6 = Saturday (7 folded to 0)
	domRestricted bool
	dowRestricted bool
	raw           string
}

var descriptors = map[string]string{
	"@yearly":   "0 0 1 1 *",
	"@annually": "0 0 1 1 *",
	"@monthly":  "0 0 1 * *",
	"@weekly":   "0 0 * * 0",
	"@daily":    "0 0 * * *",
	"@midnight": "0 0 * * *",
	"@hourly":   "0 * * * *",
}

var monthNames = map[string]int{
	"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6,
	"jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
}

var dowNames = map[string]int{
	"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6,
}

// Parse parses a 5-field cron expression or an @descriptor.
func Parse(expr string) (*Schedule, error) {
	raw := strings.TrimSpace(expr)
	if raw == "" {
		return nil, fmt.Errorf("empty expression")
	}
	if strings.HasPrefix(raw, "@") {
		exp, ok := descriptors[strings.ToLower(raw)]
		if !ok {
			return nil, fmt.Errorf("unknown descriptor %q", raw)
		}
		s, err := parseFields(exp)
		if err != nil {
			return nil, err
		}
		s.raw = raw
		return s, nil
	}
	s, err := parseFields(raw)
	if err != nil {
		return nil, err
	}
	s.raw = raw
	return s, nil
}

func parseFields(expr string) (*Schedule, error) {
	f := strings.Fields(expr)
	if len(f) != 5 {
		return nil, fmt.Errorf("expected 5 fields, got %d", len(f))
	}
	var err error
	s := &Schedule{}
	if s.Minute, _, err = parseField(f[0], 0, 59, nil); err != nil {
		return nil, fmt.Errorf("minute field: %w", err)
	}
	if s.Hour, _, err = parseField(f[1], 0, 23, nil); err != nil {
		return nil, fmt.Errorf("hour field: %w", err)
	}
	if s.DayOfMonth, s.domRestricted, err = parseField(f[2], 1, 31, nil); err != nil {
		return nil, fmt.Errorf("day-of-month field: %w", err)
	}
	if s.Month, _, err = parseField(f[3], 1, 12, monthNames); err != nil {
		return nil, fmt.Errorf("month field: %w", err)
	}
	if s.DayOfWeek, s.dowRestricted, err = parseField(f[4], 0, 7, dowNames); err != nil {
		return nil, fmt.Errorf("day-of-week field: %w", err)
	}
	// Fold 7 (Sunday) into 0.
	if s.DayOfWeek[7] {
		s.DayOfWeek[0] = true
		delete(s.DayOfWeek, 7)
	}
	return s, nil
}

// parseField parses one cron field into the set of allowed values.
// restricted reports whether the field is not a bare "*".
func parseField(field string, min, max int, names map[string]int) (map[int]bool, bool, error) {
	out := map[int]bool{}
	if field == "" {
		return nil, false, fmt.Errorf("empty field")
	}
	restricted := field != "*"
	for _, part := range strings.Split(field, ",") {
		if part == "" {
			return nil, false, fmt.Errorf("empty list item in %q", field)
		}
		base := part
		step := 1
		if i := strings.Index(part, "/"); i >= 0 {
			base = part[:i]
			n, err := strconv.Atoi(part[i+1:])
			if err != nil || n < 1 {
				return nil, false, fmt.Errorf("bad step in %q", part)
			}
			step = n
			restricted = true
		}
		var lo, hi int
		switch {
		case base == "*":
			lo, hi = min, max
		case strings.Contains(base, "-"):
			ab := strings.SplitN(base, "-", 2)
			var err error
			if lo, err = fieldValue(ab[0], names); err != nil {
				return nil, false, err
			}
			if hi, err = fieldValue(ab[1], names); err != nil {
				return nil, false, err
			}
			restricted = true
		default:
			v, err := fieldValue(base, names)
			if err != nil {
				return nil, false, err
			}
			lo, hi = v, v
			if step != 1 {
				hi = max // "N/step" means N..max by step
			}
			restricted = true
		}
		if lo < min || hi > max || lo > hi {
			return nil, false, fmt.Errorf("range %d-%d out of bounds %d-%d in %q", lo, hi, min, max, part)
		}
		for v := lo; v <= hi; v += step {
			out[v] = true
		}
	}
	if len(out) == 0 {
		return nil, false, fmt.Errorf("field %q selects no values", field)
	}
	return out, restricted, nil
}

func fieldValue(tok string, names map[string]int) (int, error) {
	if names != nil {
		if v, ok := names[strings.ToLower(tok)]; ok {
			return v, nil
		}
	}
	v, err := strconv.Atoi(tok)
	if err != nil {
		return 0, fmt.Errorf("bad value %q", tok)
	}
	return v, nil
}

func (s *Schedule) dayMatches(t time.Time) bool {
	domOK := s.DayOfMonth[t.Day()]
	dowOK := s.DayOfWeek[int(t.Weekday())]
	switch {
	case s.domRestricted && s.dowRestricted:
		return domOK || dowOK // standard cron OR semantics
	case s.domRestricted:
		return domOK
	case s.dowRestricted:
		return dowOK
	default:
		return true
	}
}

func (s *Schedule) matches(t time.Time) bool {
	return s.Minute[t.Minute()] && s.Hour[t.Hour()] &&
		s.Month[int(t.Month())] && s.dayMatches(t)
}

// Next returns the first run time strictly after from. The search is
// bounded to 5 years; an expression that can never fire (for example
// February 31) returns an error instead of looping forever.
func (s *Schedule) Next(from time.Time) (time.Time, error) {
	t := from.Truncate(time.Minute).Add(time.Minute)
	limit := from.AddDate(5, 0, 0)
	for t.Before(limit) {
		if s.matches(t) {
			return t, nil
		}
		t = t.Add(time.Minute)
	}
	return time.Time{}, fmt.Errorf("no run time within 5 years of %s (expression may be impossible, e.g. February 31)", from.Format(time.RFC3339))
}

// NextN returns the next n run times strictly after from.
func (s *Schedule) NextN(from time.Time, n int) ([]time.Time, error) {
	if n < 1 {
		return nil, fmt.Errorf("count must be >= 1")
	}
	out := make([]time.Time, 0, n)
	cur := from
	for len(out) < n {
		next, err := s.Next(cur)
		if err != nil {
			return nil, err
		}
		out = append(out, next)
		cur = next
	}
	return out, nil
}

func sortedKeys(m map[int]bool) []int {
	ks := make([]int, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Ints(ks)
	return ks
}

func everyOrList(vals []int, min, max int, label string) string {
	if len(vals) == max-min+1 {
		return "every " + label
	}
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = strconv.Itoa(v)
	}
	return label + " " + strings.Join(parts, ", ")
}

// Explain renders a plain-English summary of the schedule.
func (s *Schedule) Explain() string {
	mins := sortedKeys(s.Minute)
	hours := sortedKeys(s.Hour)
	var timePart string
	switch {
	case len(mins) == 60 && len(hours) == 24:
		timePart = "every minute"
	case len(hours) == 24:
		timePart = "at minute " + joinInts(mins) + " of every hour"
	case len(mins) == 60:
		timePart = "every minute of hour " + joinInts(hours)
	case len(mins) == 1 && len(hours) == 1:
		timePart = fmt.Sprintf("at %02d:%02d", hours[0], mins[0])
	default:
		timePart = "at minute " + joinInts(mins) + " of hour " + joinInts(hours)
	}

	var dayPart string
	months := sortedKeys(s.Month)
	monthPart := everyOrList(months, 1, 12, "month")
	if len(months) != 12 {
		names := []string{"", "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
		np := make([]string, len(months))
		for i, m := range months {
			np[i] = names[m]
		}
		monthPart = "in " + strings.Join(np, ", ")
	}
	switch {
	case s.domRestricted && s.dowRestricted:
		dayPart = "on day-of-month " + joinInts(sortedKeys(s.DayOfMonth)) + " or on " + dowList(sortedKeys(s.DayOfWeek))
	case s.domRestricted:
		dayPart = "on day-of-month " + joinInts(sortedKeys(s.DayOfMonth))
	case s.dowRestricted:
		dayPart = "on " + dowList(sortedKeys(s.DayOfWeek))
	default:
		dayPart = "every day"
	}
	return fmt.Sprintf("%s, %s, %s", timePart, dayPart, monthPart)
}

func joinInts(vals []int) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ", ")
}

func dowList(vals []int) string {
	names := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = names[v]
	}
	return strings.Join(parts, ", ")
}
