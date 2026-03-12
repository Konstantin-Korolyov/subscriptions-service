package service

import (
	"context"
	"errors"
	"time"

	"github.com/Konstantin-Korolyov/subscriptions-service/internal/model"
	"github.com/Konstantin-Korolyov/subscriptions-service/internal/repository"
	"github.com/google/uuid"
)

type SubscriptionService interface {
	Create(ctx context.Context, sub *model.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error)
	Update(ctx context.Context, sub *model.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context) ([]model.Subscription, error)
	GetTotalCost(ctx context.Context, userID *uuid.UUID, serviceName *string, startMonth, endMonth time.Time) (int, error)
}

type subscriptionService struct {
	repo repository.SubscriptionRepository
}

func NewSubscriptionService(repo repository.SubscriptionRepository) SubscriptionService {
	return &subscriptionService{repo: repo}
}

func (s *subscriptionService) Create(ctx context.Context, sub *model.Subscription) error {
	// Можно добавить валидацию
	if sub.ServiceName == "" {
		return errors.New("service name is required")
	}
	if sub.Price <= 0 {
		return errors.New("price must be positive")
	}
	if sub.UserID == uuid.Nil {
		return errors.New("user ID is required")
	}
	if sub.StartDate.IsZero() {
		return errors.New("start date is required")
	}
	// Приводим start_date к первому числу месяца
	sub.StartDate = time.Date(sub.StartDate.Year(), sub.StartDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	if sub.EndDate != nil {
		// Приводим end_date к первому числу месяца
		*sub.EndDate = time.Date(sub.EndDate.Year(), sub.EndDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	return s.repo.Create(ctx, sub)
}

func (s *subscriptionService) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *subscriptionService) Update(ctx context.Context, sub *model.Subscription) error {
	if sub.ID == uuid.Nil {
		return errors.New("id is required")
	}
	// Аналогично корректируем даты
	sub.StartDate = time.Date(sub.StartDate.Year(), sub.StartDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	if sub.EndDate != nil {
		*sub.EndDate = time.Date(sub.EndDate.Year(), sub.EndDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	return s.repo.Update(ctx, sub)
}

func (s *subscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *subscriptionService) List(ctx context.Context) ([]model.Subscription, error) {
	return s.repo.List(ctx, nil)
}

func (s *subscriptionService) GetTotalCost(ctx context.Context, userID *uuid.UUID, serviceName *string, startMonth, endMonth time.Time) (int, error) {
	// Приводим к началу месяца
	start := time.Date(startMonth.Year(), startMonth.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(endMonth.Year(), endMonth.Month(), 1, 0, 0, 0, 0, time.UTC)
	if end.Before(start) {
		return 0, errors.New("end month cannot be before start month")
	}
	return s.repo.GetTotalCost(ctx, userID, serviceName, start, end)
}
