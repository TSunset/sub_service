package handlers

import (
	"sub_service/internal/services"

	"github.com/gorilla/mux"
)

func NewRouter(service *services.SubscriptionService) *mux.Router {
	h := NewSubscriptionHandler(service)

	r := mux.NewRouter()
	r.HandleFunc("/subscriptions", h.Create).Methods("POST")
	r.HandleFunc("/subscriptions/sum", h.Sum).Methods("GET")
	r.HandleFunc("/subscriptions", h.List).Methods("GET")
	r.HandleFunc("/subscriptions/{id}", h.Get).Methods("GET")
	r.HandleFunc("/subscriptions/{id}", h.Update).Methods("PUT")
	r.HandleFunc("/subscriptions/{id}", h.Delete).Methods("DELETE")

	return r
}
