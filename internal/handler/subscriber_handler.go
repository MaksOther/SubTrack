package handler

import (
	"net/http"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/MaksOther/subtrack/internal/service"
)

type SubscriberHandler struct {
	subscribers *service.SubscriberService
}

func NewSubscriberHandler(subscribers *service.SubscriberService) *SubscriberHandler {
	return &SubscriberHandler{subscribers: subscribers}
}

type createSubscriberRequest struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

func (h *SubscriberHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createSubscriberRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalidRequestBody)
		return
	}

	subscriber, err := h.subscribers.Create(r.Context(), service.CreateSubscriberInput{
		Email:    req.Email,
		FullName: req.FullName,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, subscriber)
}
