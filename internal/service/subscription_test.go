package service

import (
	"context"
	"testing"

	"subscription-aggregator/internal/domain"
)

type fakeRepository struct {
	items []domain.Subscription
}

func (r fakeRepository) Create(context.Context, domain.Subscription) (domain.Subscription, error) {
	return domain.Subscription{}, nil
}

func (r fakeRepository) GetByID(context.Context, int64) (domain.Subscription, error) {
	return domain.Subscription{}, nil
}

func (r fakeRepository) Update(context.Context, domain.Subscription) (domain.Subscription, error) {
	return domain.Subscription{}, nil
}

func (r fakeRepository) Delete(context.Context, int64) error {
	return nil
}

func (r fakeRepository) List(context.Context, ListFilter) ([]domain.Subscription, error) {
	return r.items, nil
}

func TestTotalCountsMonthlyPriceForEachOverlapMonth(t *testing.T) {
	start, _ := domain.ParseMonth("07-2025")
	end, _ := domain.ParseMonth("09-2025")
	periodStart, _ := domain.ParseMonth("07-2025")
	periodEnd, _ := domain.ParseMonth("12-2025")

	svc := NewSubscriptionService(fakeRepository{
		items: []domain.Subscription{
			{Price: 400, StartDate: start, EndDate: &end},
		},
	})

	total, err := svc.Total(context.Background(), TotalFilter{
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
	})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1200 {
		t.Fatalf("expected total 1200, got %d", total)
	}
}
