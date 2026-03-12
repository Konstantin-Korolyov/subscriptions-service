package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Konstantin-Korolyov/subscriptions-service/internal/model"
	"github.com/Konstantin-Korolyov/subscriptions-service/internal/service"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

type SubscriptionHandler struct {
	service service.SubscriptionService
	logger  *logrus.Logger
}

func NewSubscriptionHandler(s service.SubscriptionService, logger *logrus.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{service: s, logger: logger}
}

// CreateSubscription
// @Summary Создать новую подписку
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Param subscription body model.Subscription true "Данные подписки (ID и служебные поля игнорируются)"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var sub model.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		h.logger.WithError(err).Error("Failed to decode request body")
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if err := h.service.Create(r.Context(), &sub); err != nil {
		h.logger.WithError(err).Error("Failed to create subscription")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": sub.ID})
}

// GetSubscription
// @Summary Получить подписку по ID
// @Tags Subscriptions
// @Produce json
// @Param id path string true "UUID подписки"
// @Success 200 {object} model.Subscription
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) Get(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid UUID", http.StatusBadRequest)
		return
	}
	sub, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get subscription")
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}
	if sub == nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(sub)
}

// UpdateSubscription
// @Summary Обновить подписку
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Param id path string true "UUID подписки"
// @Param subscription body model.Subscription true "Данные для обновления"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid UUID", http.StatusBadRequest)
		return
	}
	var sub model.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	sub.ID = id
	if err := h.service.Update(r.Context(), &sub); err != nil {
		h.logger.WithError(err).Error("Failed to update subscription")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

// DeleteSubscription
// @Summary Удалить подписку
// @Tags Subscriptions
// @Param id path string true "UUID подписки"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid UUID", http.StatusBadRequest)
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		h.logger.WithError(err).Error("Failed to delete subscription")
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListSubscriptions
// @Summary Список всех подписок
// @Tags Subscriptions
// @Produce json
// @Success 200 {array} model.Subscription
// @Failure 500 {object} map[string]string
// @Router /subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	subs, err := h.service.List(r.Context())
	if err != nil {
		h.logger.WithError(err).Error("Failed to list subscriptions")
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(subs)
}

// GetTotalCost
// @Summary Подсчёт суммарной стоимости подписок за период
// @Tags Statistics
// @Produce json
// @Param user_id query string false "Фильтр по ID пользователя (UUID)"
// @Param service_name query string false "Фильтр по названию сервиса"
// @Param start_month query string true "Начало периода (MM-YYYY)"
// @Param end_month query string true "Конец периода (MM-YYYY)"
// @Success 200 {object} map[string]int
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/total-cost [get]
func (h *SubscriptionHandler) GetTotalCost(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	startStr := query.Get("start_month")
	endStr := query.Get("end_month")
	if startStr == "" || endStr == "" {
		http.Error(w, "start_month and end_month are required", http.StatusBadRequest)
		return
	}
	start, err := time.Parse("01-2006", startStr)
	if err != nil {
		http.Error(w, "invalid start_month format, use MM-YYYY", http.StatusBadRequest)
		return
	}
	end, err := time.Parse("01-2006", endStr)
	if err != nil {
		http.Error(w, "invalid end_month format, use MM-YYYY", http.StatusBadRequest)
		return
	}

	uidStr := query.Get("user_id")
	h.logger.Info("Raw user_id from query: ", uidStr)
	h.logger.Info("Length of user_id: ", len(uidStr))

	var userID *uuid.UUID
	if uidStr != "" {
		uid, err := uuid.Parse(uidStr)
		if err != nil {
			h.logger.WithError(err).Error("Failed to parse UUID")
			http.Error(w, "invalid user_id UUID", http.StatusBadRequest)
			return
		}
		userID = &uid
	}

	serviceNameStr := query.Get("service_name")
	var serviceName *string
	if serviceNameStr != "" {
		serviceName = &serviceNameStr
	}

	total, err := h.service.GetTotalCost(r.Context(), userID, serviceName, start, end)
	if err != nil {
		h.logger.WithError(err).Error("Failed to calculate total cost")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(map[string]int{"total_cost": total})
}
