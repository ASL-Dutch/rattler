package archive

import (
	"testing"
	"time"
)

func TestInWindow(t *testing.T) {
	loc := time.Local
	in := time.Date(2026, 12, 24, 5, 0, 0, 0, loc)
	out := time.Date(2026, 12, 24, 9, 0, 0, 0, loc)
	if !InWindow(in, "05:00", "09:00") {
		t.Fatal("05:00 should be in window")
	}
	if InWindow(out, "05:00", "09:00") {
		t.Fatal("09:00 should be outside window")
	}
}
