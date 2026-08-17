package handler

import (
	"net/http"

	"github.com/MaksOther/subtrack/internal/model"
	"github.com/MaksOther/subtrack/internal/service"
)

type PlanHandler struct {
	plans *service.PlanService
}

func NewPlanHandler(plans *service.PlanService) *PlanHandler {
	return &PlanHandler{plans: plans}
}

type createPlanRequest struct {
	Name       string              `json:"name"`
	PriceCents int64               `json:"price_cents"`
	Period     model.BillingPeriod `json:"period"`
}

func (h *PlanHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createPlanRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, model.ErrInvalidRequestBody)
		return
	}

	plan, err := h.plans.Create(r.Context(), service.CreatePlanInput{
		Name:       req.Name,
		PriceCents: req.PriceCents,
		Period:     req.Period,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, plan)
}

func (h *PlanHandler) List(w http.ResponseWriter, r *http.Request) {
	plans, err := h.plans.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, plans)
}
