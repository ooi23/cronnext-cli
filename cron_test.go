package cronnext

import (
	"testing"
	"time"
)

func mustParse(t *testing.T, expr string) *Schedule {
	t.Helper()
	s, err := Parse(expr)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestParseFields(t *testing.T) {
	s := mustParse(t, "0,15,30,45 * * * *")
	for _, m := range []int{0, 15, 30, 45} {
		if !s.minute.values[m] {
			t.Errorf("minute %d missing", m)
		}
	}
	if !s.hour.star || !s.dom.star || !s.month.star || !s.dow.star {
		t.Fatal("expected wildcard fields")
	}
}

func TestParseRangesAndNames(t *testing.T) {
	s := mustParse(t, "*/20 9-10 * jan-mar mon-fri")
	if !s.minute.values[40] || s.minute.values[45] {
		t.Fatal("bad minute step")
	}
	if !s.month.values[1] || !s.month.values[3] || s.month.values[4] {
		t.Fatal("bad month range")
	}
	if !s.dow.values[1] || !s.dow.values[5] || s.dow.values[6] {
		t.Fatal("bad weekday range")
	}
}

func TestParseRejects(t *testing.T) {
	for _, expr := range []string{
		"* * * *", "60 * * * *", "* 24 * * *", "* * 0 * *",
		"* * * 13 *", "* * * * 7", "*/0 * * * *", "5-1 * * * *",
		"x * * * *", "1,,2 * * * *",
	} {
		if _, err := Parse(expr); err == nil {
			t.Errorf("accepted %q", expr)
		}
	}
}

func TestNextEveryFifteen(t *testing.T) {
	s := mustParse(t, "0,15,30,45 * * * *")
	got := s.Next(mustTime(t, "2024-01-01T00:07:00Z"), 3)
	want := []string{"2024-01-01T00:15:00Z", "2024-01-01T00:30:00Z", "2024-01-01T00:45:00Z"}
	assertTimes(t, got, want)
}

func TestNextDayOfMonthOrWeekday(t *testing.T) {
	s := mustParse(t, "0 0 1 * mon")
	got := s.Next(mustTime(t, "2024-04-02T00:00:00Z"), 2)
	want := []string{"2024-04-08T00:00:00Z", "2024-04-15T00:00:00Z"}
	assertTimes(t, got, want)
}

func assertTimes(t *testing.T, got []time.Time, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d times, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Format(time.RFC3339) != want[i] {
			t.Errorf("time %d = %s, want %s", i, got[i].Format(time.RFC3339), want[i])
		}
	}
}
