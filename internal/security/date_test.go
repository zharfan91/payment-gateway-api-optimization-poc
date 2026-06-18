package security

import (
	"testing"
	"time"
)

func TestSameBusinessDayAsiaJakarta(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}

	tx := time.Date(2026, 6, 18, 1, 0, 0, 0, loc)
	now := time.Date(2026, 6, 18, 23, 59, 0, 0, loc)
	if !SameBusinessDay(tx, now, loc) {
		t.Fatal("expected same Jakarta business day")
	}

	previous := time.Date(2026, 6, 17, 23, 59, 0, 0, loc)
	if SameBusinessDay(previous, now, loc) {
		t.Fatal("expected previous day to fail")
	}
}
