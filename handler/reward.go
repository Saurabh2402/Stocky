package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	log "github.com/sirupsen/logrus"

	"github.com/Saurabh2402/Stocky/store"
)

type rewardRequest struct {
	UserID         string          `json:"user_id"`
	Symbol         string          `json:"symbol"`
	Quantity       decimal.Decimal `json:"quantity"`
	RewardedAt     time.Time       `json:"rewarded_at"`
	IdempotencyKey string          `json:"idempotency_key"`
}

// problem returns what is wrong with the request, or "" if it is fine.
func (r rewardRequest) problem() string {
	if r.UserID == "" || r.Symbol == "" || r.IdempotencyKey == "" || r.RewardedAt.IsZero() {
		return "user_id, symbol, rewarded_at and idempotency_key are required"
	}
	if !r.Quantity.IsPositive() {
		return "quantity must be greater than 0"
	}
	if !r.Quantity.Round(6).Equal(r.Quantity) {
		return "quantity can have at most 6 decimal places"
	}
	// the DB column is NUMERIC(18,6), keep well inside it
	if r.Quantity.GreaterThan(decimal.NewFromInt(1_000_000)) {
		return "quantity is too large"
	}
	return ""
}

func (h *Handler) CreateReward(c *gin.Context) {
	var req rewardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorJSON(c, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Symbol = strings.ToUpper(strings.TrimSpace(req.Symbol))

	if msg := req.problem(); msg != "" {
		errorJSON(c, http.StatusBadRequest, msg)
		return
	}

	rw, created, err := h.store.CreateReward(c.Request.Context(), store.Reward{
		UserID:         req.UserID,
		Symbol:         req.Symbol,
		Quantity:       req.Quantity,
		RewardedAt:     req.RewardedAt,
		IdempotencyKey: req.IdempotencyKey,
	}, h.feeRate)
	if errors.Is(err, store.ErrNoPrice) {
		errorJSON(c, http.StatusBadRequest, "unknown stock symbol: "+req.Symbol)
		return
	}
	if err != nil {
		log.WithField("user", req.UserID).Errorf("create reward: %v", err)
		errorJSON(c, http.StatusInternalServerError, "could not record reward")
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	c.JSON(status, gin.H{
		"id":          rw.ID,
		"user_id":     rw.UserID,
		"symbol":      rw.Symbol,
		"quantity":    rw.Quantity.StringFixed(6),
		"rewarded_at": rw.RewardedAt,
	})
}
