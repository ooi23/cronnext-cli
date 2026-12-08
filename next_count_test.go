package cronnext

import (
	"testing"
	"time"
)

func TestNextZeroCount(t *testing.T) {
	sched, err := Parse("* * * * *")
	if err != nil {
		t.Fatal(err)
	}
	got := sched.Next(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), 0)
	if len(got) != 0 {
		t.Fatalf("got %d times, want 0", len(got))
	}
}
