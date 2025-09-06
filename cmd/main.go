package main

import (
	"fmt"
	"net/http"
	"os"

	"sub_service/internal/handlers"
	"sub_service/internal/storage"
	"sub_service/pkg/logger"

	"github.com/gorilla/mux"
)

func main() {
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName,
	)

	store, err := storage.NewPostgresStorage(connStr)
	if err != nil {
		logger.Errorf("failed to connect to db: %v", err)
		os.Exit(1)
	}

	h := &handlers.SubscriptionHandler{Store: store}
	r := mux.NewRouter()
	r.HandleFunc("/subscriptions", h.Create).Methods("POST")
	r.HandleFunc("/subscriptions/sum", h.Sum).Methods("GET")
	r.HandleFunc("/subscriptions", h.List).Methods("GET")
	r.HandleFunc("/subscriptions/{id}", h.Get).Methods("GET")
	r.HandleFunc("/subscriptions/{id}", h.Update).Methods("PUT")
	r.HandleFunc("/subscriptions/{id}", h.Delete).Methods("DELETE")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger.Info("service started on port %s", port)
	http.ListenAndServe(":"+port, r)
}
