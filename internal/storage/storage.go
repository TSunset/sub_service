package storage

import (
	"context"
	"database/sql"
	"time"

	"sub_service/internal/models"

	_ "github.com/lib/pq"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(connStr string) (*PostgresStorage, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	return &PostgresStorage{db: db}, nil
}

func (s *PostgresStorage) CreateSubscription(sub models.Subscription) (int, error) {
	var id int
	query := `
        INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id
    `
	err := s.db.QueryRow(
		query,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
	).Scan(&id)
	return id, err
}

func (s *PostgresStorage) GetSubscription(id int) (*models.Subscription, error) {
	query := `
        SELECT id, service_name, price, user_id, start_date, end_date
        FROM subscriptions WHERE id = $1
    `
	var sub models.Subscription
	var endDate sql.NullString
	err := s.db.QueryRow(query, id).Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&endDate,
	)
	if err != nil {
		return nil, err
	}
	if endDate.Valid {
		sub.EndDate = &endDate.String
	}
	return &sub, nil
}

func (s *PostgresStorage) ListSubscriptions(userID, serviceName string) ([]models.Subscription, error) {
	query := `
        SELECT id, service_name, price, user_id, start_date, end_date
        FROM subscriptions
        WHERE ($1 = '' OR user_id::text = $1)
          AND ($2 = '' OR service_name = $2)
    `
	rows, err := s.db.Query(query, userID, serviceName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []models.Subscription
	for rows.Next() {
		var sub models.Subscription
		var endDate sql.NullString
		err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&endDate,
		)
		if err != nil {
			return nil, err
		}
		if endDate.Valid {
			sub.EndDate = &endDate.String
		}
		subs = append(subs, sub)
	}
	return subs, nil
}

func (s *PostgresStorage) UpdateSubscription(sub models.Subscription) error {
	query := `
        UPDATE subscriptions
        SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5
        WHERE id = $6
    `
	_, err := s.db.Exec(
		query,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
		sub.ID,
	)
	return err
}

func (s *PostgresStorage) DeleteSubscription(id int) error {
	_, err := s.db.Exec("DELETE FROM subscriptions WHERE id = $1", id)
	return err
}

func (s *PostgresStorage) SumSubscriptions(userID, serviceName, startDate, endDate string) (int, error) {
	query := `
        SELECT COALESCE(SUM(price), 0)
        FROM subscriptions
        WHERE ($1 = '' OR user_id::text = $1)
          AND ($2 = '' OR service_name = $2)
          AND start_date >= $3
          AND (end_date IS NULL OR end_date <= $4)
    `
	var sum int
	err := s.db.QueryRow(query, userID, serviceName, startDate, endDate).Scan(&sum)
	return sum, err
}
