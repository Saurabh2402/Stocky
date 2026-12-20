package main

import (
	"context"
	_ "embed"
	"time"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"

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

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	defer st.Close()

	if err := st.ApplySchema(ctx, schemaSQL); err != nil {
		log.Fatalf("store: %v", err)
	}
	cancel()

	router := gin.Default()

	if err := router.Run(cfg.Addr); err != nil {
		log.Fatalf("server: %v", err)
	}
}
