package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MaksOther/subtrack/internal/config"
	"github.com/MaksOther/subtrack/internal/database"
	"github.com/MaksOther/subtrack/internal/handler"
	"github.com/MaksOther/subtrack/internal/repository"
	"github.com/MaksOther/subtrack/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	planRepo := repository.NewPlanRepository(db)
	subscriberRepo := repository.NewSubscriberRepository(db)
	subscriptionRepo := repository.NewSubscriptionRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	couponRepo := repository.NewCouponRepository(db)
	statsRepo := repository.NewStatsRepository(db)

	clock := service.SystemClock{}
	charger := selectCharger(cfg)

	planService := service.NewPlanService(planRepo)
	subscriberService := service.NewSubscriberService(subscriberRepo, clock)
	subscriptionService := service.NewSubscriptionService(subscriptionRepo, subscriberRepo, planRepo, clock)
	paymentService := service.NewPaymentService(
		paymentRepo, subscriptionRepo, planRepo, couponRepo, clock, charger, cfg.RetryInterval)
	couponService := service.NewCouponService(couponRepo, clock)
	statsService := service.NewStatsService(statsRepo, clock)

	router := handler.NewRouter(handler.Handlers{
		Plan:         handler.NewPlanHandler(planService),
		Subscriber:   handler.NewSubscriberHandler(subscriberService),
		Subscription: handler.NewSubscriptionHandler(subscriptionService),
		Payment:      handler.NewPaymentHandler(paymentService),
		Coupon:       handler.NewCouponHandler(couponService),
		Stats:        handler.NewStatsHandler(statsService),
	})

	server := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("listening on %s", cfg.HTTPAddr)
		serverErrors <- server.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-shutdown:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(ctx)
	}
}

func selectCharger(cfg config.Config) service.Charger {
	if cfg.ForceOutcome {
		return service.StaticCharger{Succeed: cfg.PaymentSuccess}
	}
	return service.RandomCharger{}
}
