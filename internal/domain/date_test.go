package domain

import "testing"

func TestOverlapMonths(t *testing.T) {
	periodStart, _ := ParseMonth("07-2025")
	periodEnd, _ := ParseMonth("12-2025")
	subscriptionStart, _ := ParseMonth("08-2025")
	subscriptionEnd, _ := ParseMonth("10-2025")

	got := OverlapMonths(periodStart, periodEnd, subscriptionStart, &subscriptionEnd)
	if got != 3 {
		t.Fatalf("expected 3 overlap months, got %d", got)
	}
}

func TestOverlapMonthsWithoutEndDate(t *testing.T) {
	periodStart, _ := ParseMonth("07-2025")
	periodEnd, _ := ParseMonth("12-2025")
	subscriptionStart, _ := ParseMonth("10-2025")

	got := OverlapMonths(periodStart, periodEnd, subscriptionStart, nil)
	if got != 3 {
		t.Fatalf("expected 3 overlap months, got %d", got)
	}
}

func TestOverlapMonthsOutsidePeriod(t *testing.T) {
	periodStart, _ := ParseMonth("07-2025")
	periodEnd, _ := ParseMonth("12-2025")
	subscriptionStart, _ := ParseMonth("01-2025")
	subscriptionEnd, _ := ParseMonth("06-2025")

	got := OverlapMonths(periodStart, periodEnd, subscriptionStart, &subscriptionEnd)
	if got != 0 {
		t.Fatalf("expected 0 overlap months, got %d", got)
	}
}
