// @title        Message Sender API
// @version      1.0
// @description  Automatic message sending system. Sends 2 pending messages every 2 minutes.
// @BasePath     /
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/lib/pq"
	echoSwagger "github.com/swaggo/echo-swagger"

	_ "message-sender/docs"
	"message-sender/internal/application/sending"
	"message-sender/internal/domain"
	"message-sender/internal/infrastructure/postgres"
	redisinfra "message-sender/internal/infrastructure/redis"
	"message-sender/internal/infrastructure/sched"
	"message-sender/internal/infrastructure/webhook"
	httpi "message-sender/internal/interfaces/http"
	"message-sender/internal/shared"
)

func main() {
	rootCtx, rootCancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer rootCancel()

	cfg := shared.NewConfig()

	db, err := sqlx.Connect("postgres", cfg.DB.URL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	db.SetMaxOpenConns(cfg.DB.MaxConnections)
	db.SetMaxIdleConns(cfg.DB.MaxConnections / 2)
	db.SetConnMaxLifetime(5 * time.Minute)

	var idempotencyChecker domain.IdempotencyChecker
	rdb, err := redisinfra.NewClient(
		cfg.Redis.Addr,
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.TTL.Duration,
	)
	if err != nil {
		log.Printf("⚠️  Redis client initialization failed: %v (idempotency disabled)", err)
		idempotencyChecker = nil
	} else {
		idempotencyChecker = rdb
		log.Printf("✅ Redis client initialized (idempotency enabled)")
		defer func() {
			if err := rdb.Close(); err != nil {
				log.Printf("redis close: %v", err)
			}
		}()
	}

	repo := postgres.NewMessageRepository(db)
	sndr := webhook.NewSender(cfg.Webhook.URL, cfg.Webhook.AuthKey, cfg.Webhook.Timeout.Duration)

	workerID, err := os.Hostname()
	if err != nil || workerID == "" {
		workerID = fmt.Sprintf("worker-%d", os.Getpid())
	}

	svc := &sending.Service{
		Repo:               repo,
		Sender:             sndr,
		IdempotencyChecker: idempotencyChecker,
		BatchSize:          2,
		Timeout:            25 * time.Second,
		WorkerID:           workerID,
	}

	scheduler := &sched.TickerScheduler{
		Interval: cfg.Schedule.Interval.Duration,
		Service:  svc,
	}

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Logger(), middleware.Recover())

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	httpi.RegisterRoutes(e, &httpi.SchedulerHandler{
		Sched:  scheduler,
		AppCtx: rootCtx,
		Repo:   repo,
	})

	if err := scheduler.Start(rootCtx); err != nil {
		log.Fatalf("scheduler start failed: %v", err)
	}
	log.Println("✅ Scheduler started automatically")

	addr := ":" + cfg.App.Port
	go func() {
		log.Printf("listening on %s", addr)
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("echo start: %v", err)
		}
	}()

	<-rootCtx.Done()
	log.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := e.Shutdown(shutdownCtx); err != nil {
		log.Printf("echo shutdown: %v", err)
	}

	_ = scheduler.Stop(context.Background())

	if err := db.Close(); err != nil {
		log.Printf("db close: %v", err)
	}
}
