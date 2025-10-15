package services

import (
	"errors"
	"sub_service/internal/models"
	"sub_service/internal/repository"
	"time"
)

type SubscriptionService struct {
	repo *repository.SubscriptionRepository
}

func NewSubscriptionService(r *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: r}
}

func (s *SubscriptionService) Create(sub models.Subscription) (int, error) {
	if sub.ServiceName == "" {
		return 0, errors.New("service_name cannot be empty")
	}
	if sub.Price < 0 {
		return 0, errors.New("price cannot be negative")
	}
	if sub.StartDate.IsZero() {
		sub.StartDate = time.Now().UTC()
	}
	return s.repo.Create(sub)
}

func (s *SubscriptionService) Get(id int) (models.Subscription, error) {
	if id <= 0 {
		return models.Subscription{}, errors.New("invalid id")
	}
	return s.repo.Get(id)
}

func (s *SubscriptionService) List(userID, serviceName string) ([]models.Subscription, error) {
	return s.repo.List(userID, serviceName)
}

func (s *SubscriptionService) Update(sub models.Subscription) error {
	if sub.ID <= 0 {
		return errors.New("invalid id")
	}
	return s.repo.Update(sub)
}

func (s *SubscriptionService) Delete(id int) error {
	if id <= 0 {
		return errors.New("invalid id")
	}
	return s.repo.Delete(id)
}

func (s *SubscriptionService) Sum(userID, serviceName, startDateStr, endDateStr string) (int, error) {
	var startDate, endDate time.Time
	var err error
	layout := time.RFC3339

	if startDateStr != "" {
		startDate, err = time.Parse(layout, startDateStr)
		if err != nil {
			return 0, errors.New("invalid start_date format, expected RFC3339")
		}
	} else {
		startDate = time.Time{}
	}

	if endDateStr != "" {
		endDate, err = time.Parse(layout, endDateStr)
		if err != nil {
			return 0, errors.New("invalid end_date format, expected RFC3339")
		}
	} else {
		endDate = time.Now().UTC()
	}

	return s.repo.Sum(userID, serviceName, startDate, endDate)
}
