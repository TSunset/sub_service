package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"sub_service/internal/models"
	"sub_service/internal/services"
	"sub_service/pkg/logger"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type SubscriptionHandler struct {
	service *services.SubscriptionService
}

func NewSubscriptionHandler(s *services.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: s}
}

func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ServiceName string  `json:"service_name"`
		Price       int     `json:"price"`
		UserID      string  `json:"user_id"`
		StartDate   string  `json:"start_date,omitempty"`
		EndDate     *string `json:"end_date,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		logger.Log.Warn(r.Context(), "invalid request body", map[string]interface{}{"error": err.Error()})
		return
	}

	// Конвертация дат в RFC3339
	startDate := time.Now()
	if input.StartDate != "" {
		if t, err := time.Parse(time.RFC3339, input.StartDate); err == nil {
			startDate = t
		} else {
			http.Error(w, "invalid start_date format, expected RFC3339", http.StatusBadRequest)
			return
		}
	}

	var endDate *time.Time
	if input.EndDate != nil && *input.EndDate != "" {
		if t, err := time.Parse(time.RFC3339, *input.EndDate); err == nil {
			endDate = &t
		} else {
			http.Error(w, "invalid end_date format, expected RFC3339", http.StatusBadRequest)
			return
		}
	}

	// Проверка и конвертация UUID
	uidParsed, err := uuid.Parse(input.UserID)
	if err != nil {
		http.Error(w, "invalid user_id", http.StatusBadRequest)
		return
	}

	sub := models.Subscription{
		ServiceName: input.ServiceName,
		Price:       input.Price,
		UserID:      uidParsed.String(), // <- UUID в string
		StartDate:   startDate,
		EndDate:     endDate,
	}

	id, err := h.service.Create(sub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		logger.Log.Error(r.Context(), "failed to create subscription", map[string]interface{}{"error": err.Error()})
		return
	}

	sub.ID = id
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(sub)

	logger.Log.Info(r.Context(), "subscription created", map[string]interface{}{"id": id})
}

func (h *SubscriptionHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	sub, err := h.service.Get(id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		logger.Log.Error(r.Context(), "subscription not found", map[string]interface{}{"id": id, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(sub)
	logger.Log.Info(r.Context(), "subscription fetched", map[string]interface{}{"id": id})
}

func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")

	subs, err := h.service.List(userID, serviceName)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		logger.Log.Error(r.Context(), "failed to list subscriptions", map[string]interface{}{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(subs)
	logger.Log.Info(r.Context(), "subscriptions listed", map[string]interface{}{
		"count":       len(subs),
		"user_id":     userID,
		"serviceName": serviceName,
	})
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

	if err := h.service.Update(sub); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		logger.Log.Error(r.Context(), "failed to update subscription", map[string]interface{}{"id": id, "error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusNoContent)
	logger.Log.Info(r.Context(), "subscription updated", map[string]interface{}{"id": id})
}

func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := h.service.Delete(id); err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		logger.Log.Error(r.Context(), "failed to delete subscription", map[string]interface{}{"id": id, "error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusNoContent)
	logger.Log.Info(r.Context(), "subscription deleted", map[string]interface{}{"id": id})
}

func (h *SubscriptionHandler) Sum(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")

	sum, err := h.service.Sum(userID, serviceName, startDate, endDate)
	if err != nil {
		http.Error(w, "invalid request: "+err.Error(), http.StatusBadRequest)
		logger.Log.Error(r.Context(), "failed to sum subscriptions", map[string]interface{}{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]int{"sum": sum})

	logger.Log.Info(r.Context(), "subscriptions sum calculated", map[string]interface{}{
		"user_id":     userID,
		"serviceName": serviceName,
		"startDate":   startDate,
		"endDate":     endDate,
		"sum":         sum,
	})
}
