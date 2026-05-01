package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"subscription-aggregator/internal/domain"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-5][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

type Repository interface {
	Create(ctx context.Context, sub domain.Subscription) (domain.Subscription, error)
	GetByID(ctx context.Context, id int64) (domain.Subscription, error)
	Update(ctx context.Context, sub domain.Subscription) (domain.Subscription, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter ListFilter) ([]domain.Subscription, error)
}

type SubscriptionService struct {
	repo Repository
}

type CreateSubscriptionInput struct {
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

type UpdateSubscriptionInput = CreateSubscriptionInput

type ListFilter struct {
	UserID      string
	ServiceName string
	Limit       int
	Offset      int
}

type TotalFilter struct {
	UserID      string
	ServiceName string
	PeriodStart time.Time
	PeriodEnd   time.Time
}

func NewSubscriptionService(repo Repository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) Create(ctx context.Context, input CreateSubscriptionInput) (domain.Subscription, error) {
	sub, err := inputToSubscription(input)
	if err != nil {
		return domain.Subscription{}, err
	}
	return s.repo.Create(ctx, sub)
}

func (s *SubscriptionService) GetByID(ctx context.Context, id int64) (domain.Subscription, error) {
	if id <= 0 {
		return domain.Subscription{}, fmt.Errorf("%w: id must be positive", domain.ErrValidation)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *SubscriptionService) Update(ctx context.Context, id int64, input UpdateSubscriptionInput) (domain.Subscription, error) {
	if id <= 0 {
		return domain.Subscription{}, fmt.Errorf("%w: id must be positive", domain.ErrValidation)
	}
	sub, err := inputToSubscription(input)
	if err != nil {
		return domain.Subscription{}, err
	}
	sub.ID = id
	return s.repo.Update(ctx, sub)
}

func (s *SubscriptionService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", domain.ErrValidation)
	}
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context, filter ListFilter) ([]domain.Subscription, error) {
	if filter.UserID != "" && !uuidPattern.MatchString(filter.UserID) {
		return nil, fmt.Errorf("%w: user_id must be UUID", domain.ErrValidation)
	}
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 50
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	return s.repo.List(ctx, filter)
}

func (s *SubscriptionService) Total(ctx context.Context, filter TotalFilter) (int, error) {
	if filter.UserID != "" && !uuidPattern.MatchString(filter.UserID) {
		return 0, fmt.Errorf("%w: user_id must be UUID", domain.ErrValidation)
	}
	if filter.PeriodStart.IsZero() || filter.PeriodEnd.IsZero() {
		return 0, fmt.Errorf("%w: period_start and period_end are required", domain.ErrValidation)
	}
	if filter.PeriodEnd.Before(filter.PeriodStart) {
		return 0, fmt.Errorf("%w: period_end must be greater than or equal to period_start", domain.ErrValidation)
	}

	subs, err := s.repo.List(ctx, ListFilter{
		UserID:      filter.UserID,
		ServiceName: filter.ServiceName,
		Limit:       100,
		Offset:      0,
	})
	if err != nil {
		return 0, err
	}

	total := 0
	for _, sub := range subs {
		months := domain.OverlapMonths(filter.PeriodStart, filter.PeriodEnd, sub.StartDate, sub.EndDate)
		total += months * sub.Price
	}
	return total, nil
}

func inputToSubscription(input CreateSubscriptionInput) (domain.Subscription, error) {
	serviceName := strings.TrimSpace(input.ServiceName)
	if serviceName == "" {
		return domain.Subscription{}, fmt.Errorf("%w: service_name is required", domain.ErrValidation)
	}
	if input.Price <= 0 {
		return domain.Subscription{}, fmt.Errorf("%w: price must be positive", domain.ErrValidation)
	}
	if !uuidPattern.MatchString(input.UserID) {
		return domain.Subscription{}, fmt.Errorf("%w: user_id must be UUID", domain.ErrValidation)
	}
	startDate, err := domain.ParseMonth(input.StartDate)
	if err != nil {
		return domain.Subscription{}, err
	}

	var endDate *time.Time
	if input.EndDate != nil && strings.TrimSpace(*input.EndDate) != "" {
		parsed, err := domain.ParseMonth(*input.EndDate)
		if err != nil {
			return domain.Subscription{}, err
		}
		if parsed.Before(startDate) {
			return domain.Subscription{}, fmt.Errorf("%w: end_date must be greater than or equal to start_date", domain.ErrValidation)
		}
		endDate = &parsed
	}

	return domain.Subscription{
		ServiceName: serviceName,
		Price:       input.Price,
		UserID:      input.UserID,
		StartDate:   startDate,
		EndDate:     endDate,
	}, nil
}
