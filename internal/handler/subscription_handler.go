package handler

import (
	"net/http"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/MaksOther/subtrack/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type SubscriptionHandler struct {
	subscriptions *service.SubscriptionService
}

func NewSubscriptionHandler(subscriptions *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{subscriptions: subscriptions}
}

type createSubscriptionRequest struct {
	SubscriberID uuid.UUID `json:"subscriber_id"`
	PlanID       uuid.UUID `json:"plan_id"`
}

func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createSubscriptionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalidRequestBody)
		return
	}

	subscription, err := h.subscriptions.Create(r.Context(), service.CreateSubscriptionInput{
		SubscriberID: req.SubscriberID,
		PlanID:       req.PlanID,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, subscription)
}

func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, model.ErrInvalidID)
		return
	}

	subscription, err := h.subscriptions.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, subscription)
}
