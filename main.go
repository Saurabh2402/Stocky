package main

import (
	"context"
	_ "embed"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"

	"github.com/Saurabh2402/Stocky/handler"
	"github.com/Saurabh2402/Stocky/price"
	"github.com/Saurabh2402/Stocky/store"
)

//go:embed schema.sql
var schemaSQL string

func main() {
	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	log.WithField("addr", cfg.Addr).Info("Starting Stocky")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	startCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	st, err := store.New(startCtx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	defer st.Close()

	if err := st.ApplySchema(startCtx, schemaSQL); err != nil {
		log.Fatalf("store: %v", err)
	}
	cancel()

	go price.Run(ctx, price.NewMockFeed(), st, cfg.PriceEvery)

	h := handler.New(st, cfg.FeeRate, cfg.Location)

	router := gin.Default()
	router.POST("/reward", h.CreateReward)
	router.GET("/today-stocks/:userId", h.TodayStocks)
	router.GET("/historical-inr/:userId", h.HistoricalINR)
	router.GET("/stats/:userId", h.Stats)
	router.GET("/portfolio/:userId", h.Portfolio)

	srv := &http.Server{Addr: cfg.Addr, Handler: router}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down")

	shutCtx, done := context.WithTimeout(context.Background(), 5*time.Second)
	defer done()
	if err := srv.Shutdown(shutCtx); err != nil {
		log.Errorf("shutdown: %v", err)
	}
}
