package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"sub_service/internal/models"
	"sub_service/internal/storage"
	"sub_service/pkg/logger"

	"github.com/gorilla/mux"
)

type SubscriptionHandler struct {
	Store *storage.PostgresStorage
}

func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var sub models.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		logger.Error("decode error: %v", err)
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	id, err := h.Store.CreateSubscription(sub)
	if err != nil {
		logger.Error("create error: %v", err)
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	sub.ID = id
	logger.Info("subscription created: %+v", sub)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

func (h *SubscriptionHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	sub, err := h.Store.GetSubscription(id)
	if err != nil {
		logger.Error("get error: %v", err)
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	logger.Info("subscription fetched: %+v", sub)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")
	subs, err := h.Store.ListSubscriptions(userID, serviceName)
	if err != nil {
		logger.Error("list error: %v", err)
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	logger.Info("subscriptions listed: count=%d user_id=%s service=%s", len(subs), userID, serviceName)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
}

func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var sub models.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	sub.ID = id
	if err := h.Store.UpdateSubscription(sub); err != nil {
		logger.Error("update error: %v", err)
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	logger.Info("subscription updated: %+v", sub)
	w.WriteHeader(http.StatusNoContent)
}

func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.Store.DeleteSubscription(id); err != nil {
		logger.Errorf("delete error: %v", err)
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	logger.Info("subscription deleted: id=%d", id)
	w.WriteHeader(http.StatusNoContent)
}

func (h *SubscriptionHandler) Sum(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")

	sum, err := h.Store.SumSubscriptions(userID, serviceName, startDate, endDate)
	if err != nil {
		logger.Error("sum error: %v", err)
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	logger.Info("subscriptions sum: user_id=%s service=%s start=%s end=%s sum=%d",
		userID, serviceName, startDate, endDate, sum)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"sum": sum})
}
