package main

import (
	"strings"
	"testing"
	"time"
)

func mustParse(t *testing.T, expr string) *Schedule {
	t.Helper()
	s, err := Parse(expr)
	if err != nil {
		t.Fatalf("Parse(%q): %v", expr, err)
	}
	return s
}

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestNextEvery15Minutes(t *testing.T) {
	s := mustParse(t, "*/15 * * * *")
	got, err := s.Next(at("2026-01-05T10:07:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	if want := at("2026-01-05T10:15:00Z"); !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestNextWeekdayMorning(t *testing.T) {
	// 2026-01-05 is a Monday. From Friday 2026-01-02 10:00, the next
	// weekday 09:30 is Monday 2026-01-05 09:30.
	s := mustParse(t, "30 9 * * mon-fri")
	got, err := s.Next(at("2026-01-02T10:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	if want := at("2026-01-05T09:30:00Z"); !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestNextDescriptor(t *testing.T) {
	s := mustParse(t, "@daily")
	got, err := s.Next(at("2026-06-15T13:45:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	if want := at("2026-06-16T00:00:00Z"); !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestNextLeapDay(t *testing.T) {
	s := mustParse(t, "0 0 29 2 *")
	got, err := s.Next(at("2027-03-01T00:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	if want := at("2028-02-29T00:00:00Z"); !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestImpossibleExpression(t *testing.T) {
	s := mustParse(t, "0 0 31 2 *") // February 31 never happens
	if _, err := s.Next(at("2026-01-01T00:00:00Z")); err == nil {
		t.Fatal("expected error for February 31")
	}
}

func TestDOMDOWOrSemantics(t *testing.T) {
	// Both restricted: fires on the 15th OR on Wednesdays.
	// 2026-01-05 is a Monday; next hit is Wednesday 2026-01-07.
	s := mustParse(t, "0 12 15 * 3")
	got, err := s.Next(at("2026-01-05T00:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	if want := at("2026-01-07T12:00:00Z"); !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestSundayAs7(t *testing.T) {
	s := mustParse(t, "0 0 * * 7")
	got, err := s.Next(at("2026-01-05T00:00:00Z")) // Monday
	if err != nil {
		t.Fatal(err)
	}
	if want := at("2026-01-11T00:00:00Z"); !got.Equal(want) { // Sunday
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestNextN(t *testing.T) {
	s := mustParse(t, "0 0 1 * *")
	got, err := s.NextN(at("2026-01-15T00:00:00Z"), 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []time.Time{at("2026-02-01T00:00:00Z"), at("2026-03-01T00:00:00Z"), at("2026-04-01T00:00:00Z")}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Fatalf("index %d: got %v want %v", i, got[i], want[i])
		}
	}
}

func TestStepRange(t *testing.T) {
	s := mustParse(t, "0 9-17/2 * * *")
	got, err := s.Next(at("2026-01-05T10:30:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	if want := at("2026-01-05T11:00:00Z"); !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	for _, expr := range []string{
		"", "* * * *", "* * * * * *", "61 * * * *", "* 24 * * *",
		"* * 0 * *", "* * * 13 *", "* * * * 8", "*/0 * * * *",
		"a b c d e", "@fortnightly", "5-2 * * * *",
	} {
		if _, err := Parse(expr); err == nil {
			t.Errorf("Parse(%q): expected error, got none", expr)
		}
	}
}

func TestMonthNames(t *testing.T) {
	s := mustParse(t, "0 0 1 jan *")
	got, err := s.Next(at("2026-06-01T00:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	if want := at("2027-01-01T00:00:00Z"); !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestExplain(t *testing.T) {
	s := mustParse(t, "30 9 * * mon-fri")
	got := s.Explain()
	if !strings.Contains(got, "09:30") || !strings.Contains(got, "Mon") {
		t.Fatalf("unexpected explanation: %q", got)
	}
	s2 := mustParse(t, "@hourly")
	if got := s2.Explain(); !strings.Contains(got, "minute 0") {
		t.Fatalf("unexpected explanation: %q", got)
	}
}
