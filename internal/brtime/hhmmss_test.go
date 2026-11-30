package brtime

import (
	"testing"
	"time"
)

func TestFormatHHMMSSSaoPaulo(t *testing.T) {
	utc := time.Date(2026, 1, 15, 2, 30, 7, 0, time.UTC)
	if got := FormatHHMMSS(utc); got != 233007 {
		t.Fatalf("FormatHHMMSS = %d, want 233007", got)
	}
}
