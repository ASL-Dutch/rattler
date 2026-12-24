package archive

import (
	"testing"
	"time"
)

func TestCutoffThreeCalendarYears(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	now := time.Date(2026, 12, 24, 14, 0, 0, 0, loc)
	got := Cutoff(now, 3)
	want := time.Date(2024, 1, 1, 0, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("Cutoff=%v want %v", got, want)
	}
}

func TestShouldArchiveByCutoff(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	cutoff := time.Date(2024, 1, 1, 0, 0, 0, 0, loc)
	old := time.Date(2023, 12, 31, 23, 59, 59, 0, loc)
	active := time.Date(2024, 1, 1, 0, 0, 0, 0, loc)
	if !ShouldArchive(old, cutoff) {
		t.Fatal("2023-12-31 should archive")
	}
	if ShouldArchive(active, cutoff) {
		t.Fatal("2024-01-01 should stay active")
	}
}
