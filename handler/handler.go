package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"

	"github.com/Saurabh2402/Stocky/store"
)

type Handler struct {
	store   *store.Store
	feeRate decimal.Decimal
	loc     *time.Location
}

func New(st *store.Store, feeRate decimal.Decimal, loc *time.Location) *Handler {
	return &Handler{store: st, feeRate: feeRate, loc: loc}
}

func errorJSON(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}
