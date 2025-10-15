package repository

import (
	"database/sql"
	"sub_service/internal/models"
	"time"
)

type SubscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

// Create добавляет новую подписку
func (r *SubscriptionRepository) Create(sub models.Subscription) (int, error) {
	var id int
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	err := r.db.QueryRow(query,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
	).Scan(&id)
	return id, err
}

// Get возвращает подписку по ID
func (r *SubscriptionRepository) Get(id int) (models.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE id = $1
	`
	var sub models.Subscription
	var endDate sql.NullTime
	err := r.db.QueryRow(query, id).Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&endDate,
	)
	if err != nil {
		return models.Subscription{}, err
	}
	if endDate.Valid {
		sub.EndDate = &endDate.Time
	} else {
		sub.EndDate = nil
	}
	return sub, nil
}

// List возвращает список подписок по фильтрам
func (r *SubscriptionRepository) List(userID, serviceName string) ([]models.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE ($1 = '' OR user_id::text = $1)
		  AND ($2 = '' OR service_name = $2)
	`
	rows, err := r.db.Query(query, userID, serviceName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []models.Subscription
	for rows.Next() {
		var sub models.Subscription
		var endDate sql.NullTime
		if err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&endDate,
		); err != nil {
			return nil, err
		}
		if endDate.Valid {
			sub.EndDate = &endDate.Time
		} else {
			sub.EndDate = nil
		}
		subs = append(subs, sub)
	}
	return subs, nil
}

// Update обновляет подписку
func (r *SubscriptionRepository) Update(sub models.Subscription) error {
	query := `
		UPDATE subscriptions
		SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5
		WHERE id = $6
	`
	_, err := r.db.Exec(query,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
		sub.ID,
	)
	return err
}

// Delete удаляет подписку
func (r *SubscriptionRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM subscriptions WHERE id = $1", id)
	return err
}

// Sum возвращает сумму цен подписок по фильтрам и датам
func (r *SubscriptionRepository) Sum(userID, serviceName string, startDate, endDate time.Time) (int, error) {
	query := `
		SELECT COALESCE(SUM(price), 0)
		FROM subscriptions
		WHERE ($1 = '' OR user_id::text = $1)
		  AND ($2 = '' OR service_name = $2)
		  AND start_date >= $3
		  AND (end_date IS NULL OR end_date <= $4)
	`
	var sum int
	err := r.db.QueryRow(query, userID, serviceName, startDate, endDate).Scan(&sum)
	return sum, err
}
