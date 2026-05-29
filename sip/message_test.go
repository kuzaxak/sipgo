package sip

import "testing"

func TestRFC4028SessionIntervalTooSmallStatus(t *testing.T) {
	if StatusSessionIntervalTooSmall != 422 {
		t.Fatalf("StatusSessionIntervalTooSmall = %d, want 422", StatusSessionIntervalTooSmall)
	}
}
