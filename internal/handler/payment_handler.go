package handler

import (
	"net/http"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/MaksOther/subtrack/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type PaymentHandler struct {
	payments *service.PaymentService
}

func NewPaymentHandler(payments *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{payments: payments}
}

type chargeRequest struct {
	CouponCode string `json:"coupon_code"`
}

func (h *PaymentHandler) Charge(w http.ResponseWriter, r *http.Request) {
	subscriptionID, err := uuid.Parse(chi.URLParam(r, "subscription_id"))
	if err != nil {
		writeError(w, model.ErrInvalidID)
		return
	}

	var req chargeRequest
	if r.ContentLength > 0 {
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, model.ErrInvalidRequestBody)
			return
		}
	}

	payment, err := h.payments.Charge(r.Context(), service.ChargeInput{
		SubscriptionID: subscriptionID,
		CouponCode:     req.CouponCode,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, payment)
}
