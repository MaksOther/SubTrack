package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/MaksOther/subtrack/internal/model"
)

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, err error) {
	writeJSON(w, statusForError(err), errorResponse{Error: err.Error()})
}

func statusForError(err error) int {
	switch {
	case errors.Is(err, model.ErrPlanNotFound),
		errors.Is(err, model.ErrSubscriberNotFound),
		errors.Is(err, model.ErrSubscriptionNotFound),
		errors.Is(err, model.ErrCouponNotFound):
		return http.StatusNotFound

	case errors.Is(err, model.ErrDuplicateCouponCode),
		errors.Is(err, model.ErrDuplicateEmail):
		return http.StatusConflict

	case errors.Is(err, model.ErrInvalidRequestBody),
		errors.Is(err, model.ErrInvalidID):
		return http.StatusBadRequest

	case errors.Is(err, model.ErrInvalidBillingPeriod),
		errors.Is(err, model.ErrInvalidName),
		errors.Is(err, model.ErrInvalidPrice),
		errors.Is(err, model.ErrInvalidEmail),
		errors.Is(err, model.ErrInvalidDiscount),
		errors.Is(err, model.ErrCouponExpired),
		errors.Is(err, model.ErrSubscriptionCanceled):
		return http.StatusUnprocessableEntity

	default:
		return http.StatusInternalServerError
	}
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}
