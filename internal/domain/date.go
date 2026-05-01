package domain

import (
	"fmt"
	"time"
)

func ParseMonth(value string) (time.Time, error) {
	parsed, err := time.Parse("01-2006", value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: date must have MM-YYYY format", ErrValidation)
	}
	return parsed, nil
}

func MonthsInclusive(start, end time.Time) int {
	start = monthStart(start)
	end = monthStart(end)
	if end.Before(start) {
		return 0
	}
	return (end.Year()-start.Year())*12 + int(end.Month()-start.Month()) + 1
}

func OverlapMonths(periodStart, periodEnd, subscriptionStart time.Time, subscriptionEnd *time.Time) int {
	from := maxMonth(periodStart, subscriptionStart)
	to := periodEnd
	if subscriptionEnd != nil {
		to = minMonth(periodEnd, *subscriptionEnd)
	}
	return MonthsInclusive(from, to)
}

func monthStart(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func maxMonth(a, b time.Time) time.Time {
	a = monthStart(a)
	b = monthStart(b)
	if a.After(b) {
		return a
	}
	return b
}

func minMonth(a, b time.Time) time.Time {
	a = monthStart(a)
	b = monthStart(b)
	if a.Before(b) {
		return a
	}
	return b
}
