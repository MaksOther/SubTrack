package handler_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/MaksOther/subtrack/internal/handler"
	"github.com/MaksOther/subtrack/internal/model"
	"github.com/MaksOther/subtrack/internal/repository"
	"github.com/MaksOther/subtrack/internal/service"
	_ "github.com/lib/pq"
)

func setupServer(t *testing.T) *httptest.Server {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("ping database: %v", err)
	}
	resetSchema(t, db)

	clock := service.SystemClock{}
	charger := service.StaticCharger{Succeed: true}

	planRepo := repository.NewPlanRepository(db)
	subscriberRepo := repository.NewSubscriberRepository(db)
	subscriptionRepo := repository.NewSubscriptionRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	couponRepo := repository.NewCouponRepository(db)
	statsRepo := repository.NewStatsRepository(db)

	router := handler.NewRouter(handler.Handlers{
		Plan:         handler.NewPlanHandler(service.NewPlanService(planRepo)),
		Subscriber:   handler.NewSubscriberHandler(service.NewSubscriberService(subscriberRepo, clock)),
		Subscription: handler.NewSubscriptionHandler(service.NewSubscriptionService(subscriptionRepo, subscriberRepo, planRepo, clock)),
		Payment:      handler.NewPaymentHandler(service.NewPaymentService(paymentRepo, subscriptionRepo, planRepo, couponRepo, clock, charger, time.Hour)),
		Coupon:       handler.NewCouponHandler(service.NewCouponService(couponRepo, clock)),
		Stats:        handler.NewStatsHandler(service.NewStatsService(statsRepo, clock)),
	})

	server := httptest.NewServer(router)
	t.Cleanup(func() {
		server.Close()
		db.Close()
	})
	return server
}

func resetSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	statements := []string{
		"DROP TABLE IF EXISTS payments",
		"DROP TABLE IF EXISTS coupons",
		"DROP TABLE IF EXISTS subscriptions",
		"DROP TABLE IF EXISTS subscribers",
		"DROP TABLE IF EXISTS plans",
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(context.Background(), statement); err != nil {
			t.Fatalf("drop: %v", err)
		}
	}

	migration, err := os.ReadFile("../../migrations/0001_init.up.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), string(migration)); err != nil {
		t.Fatalf("apply migration: %v", err)
	}
}

func postJSON(t *testing.T, url string, body any, out any) *http.Response {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("post %s: %v", url, err)
	}
	if out != nil && resp.Body != nil {
		defer resp.Body.Close()
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("decode %s: %v", url, err)
		}
	}
	return resp
}

func TestCreateAndListPlans(t *testing.T) {
	server := setupServer(t)

	var created model.Plan
	resp := postJSON(t, server.URL+"/plans", map[string]any{
		"name":        "Pro",
		"price_cents": 1999,
		"period":      "monthly",
	}, &created)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	if created.Name != "Pro" || created.PriceCents != 1999 {
		t.Fatalf("unexpected plan: %+v", created)
	}

	listResp, err := http.Get(server.URL + "/plans")
	if err != nil {
		t.Fatalf("get plans: %v", err)
	}
	defer listResp.Body.Close()

	var plans []model.Plan
	if err := json.NewDecoder(listResp.Body).Decode(&plans); err != nil {
		t.Fatalf("decode plans: %v", err)
	}
	if len(plans) != 1 || plans[0].ID != created.ID {
		t.Fatalf("expected the created plan in list, got %+v", plans)
	}
}

func TestSubscriptionChargeFlow(t *testing.T) {
	server := setupServer(t)

	var plan model.Plan
	postJSON(t, server.URL+"/plans", map[string]any{
		"name": "Pro", "price_cents": 1000, "period": "monthly",
	}, &plan)

	var subscriber model.Subscriber
	postJSON(t, server.URL+"/subscribers", map[string]any{
		"email": "user@example.com", "full_name": "Test User",
	}, &subscriber)

	var subscription model.Subscription
	postJSON(t, server.URL+"/subscriptions", map[string]any{
		"subscriber_id": subscriber.ID, "plan_id": plan.ID,
	}, &subscription)

	var payment model.Payment
	chargeResp := postJSON(t, server.URL+"/payments/"+subscription.ID.String()+"/charge", map[string]any{}, &payment)
	if chargeResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 on charge, got %d", chargeResp.StatusCode)
	}
	if payment.Status != model.PaymentStatusSucceeded {
		t.Fatalf("expected succeeded payment, got %s", payment.Status)
	}

	getResp, err := http.Get(server.URL + "/subscriptions/" + subscription.ID.String())
	if err != nil {
		t.Fatalf("get subscription: %v", err)
	}
	defer getResp.Body.Close()

	var fetched model.Subscription
	if err := json.NewDecoder(getResp.Body).Decode(&fetched); err != nil {
		t.Fatalf("decode subscription: %v", err)
	}
	if fetched.Status != model.SubscriptionStatusActive {
		t.Fatalf("expected active subscription, got %s", fetched.Status)
	}

	statsResp, err := http.Get(server.URL + "/stats")
	if err != nil {
		t.Fatalf("get stats: %v", err)
	}
	defer statsResp.Body.Close()

	var stats model.Stats
	if err := json.NewDecoder(statsResp.Body).Decode(&stats); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if stats.TotalRevenueCents != 1000 || stats.ActiveSubscriptions != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}
