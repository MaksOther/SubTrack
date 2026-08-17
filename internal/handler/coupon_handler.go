package handler

import (
	"net/http"
	"time"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/MaksOther/subtrack/internal/service"
)

type CouponHandler struct {
	coupons *service.CouponService
}

func NewCouponHandler(coupons *service.CouponService) *CouponHandler {
	return &CouponHandler{coupons: coupons}
}

type createCouponRequest struct {
	Code            string    `json:"code"`
	DiscountPercent int       `json:"discount_percent"`
	ExpiresAt       time.Time `json:"expires_at"`
}

func (h *CouponHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createCouponRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalidRequestBody)
		return
	}

	coupon, err := h.coupons.Create(r.Context(), service.CreateCouponInput{
		Code:            req.Code,
		DiscountPercent: req.DiscountPercent,
		ExpiresAt:       req.ExpiresAt,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, coupon)
}

type applyCouponRequest struct {
	Code        string `json:"code"`
	AmountCents int64  `json:"amount_cents"`
}

func (h *CouponHandler) Apply(w http.ResponseWriter, r *http.Request) {
	var req applyCouponRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalidRequestBody)
		return
	}

	result, err := h.coupons.Apply(r.Context(), req.Code, req.AmountCents)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
