package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Handlers struct {
	Plan         *PlanHandler
	Subscriber   *SubscriberHandler
	Subscription *SubscriptionHandler
	Payment      *PaymentHandler
	Coupon       *CouponHandler
	Stats        *StatsHandler
}

func NewRouter(h Handlers) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/plans", func(r chi.Router) {
		r.Post("/", h.Plan.Create)
		r.Get("/", h.Plan.List)
	})

	r.Post("/subscribers", h.Subscriber.Create)

	r.Route("/subscriptions", func(r chi.Router) {
		r.Post("/", h.Subscription.Create)
		r.Get("/{id}", h.Subscription.GetByID)
	})

	r.Post("/payments/{subscription_id}/charge", h.Payment.Charge)

	r.Route("/coupons", func(r chi.Router) {
		r.Post("/", h.Coupon.Create)
		r.Post("/apply", h.Coupon.Apply)
	})

	r.Get("/stats", h.Stats.Get)

	return r
}
