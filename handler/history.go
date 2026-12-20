package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type historyLine struct {
	Symbol     string    `json:"symbol"`
	Quantity   string    `json:"quantity"`
	ClosePrice string    `json:"close_price"`
	PriceAsOf  time.Time `json:"price_as_of"`
	INRValue   string    `json:"inr_value"`
}

type historyDay struct {
	Date      string        `json:"date"`
	INRValue  string        `json:"inr_value"`
	Breakdown []historyLine `json:"breakdown"`
}

func (h *Handler) HistoricalINR(c *gin.Context) {
	userID := c.Param("userId")
	todayStart, _ := h.today()

	rows, err := h.store.PastDays(c.Request.Context(), userID, h.loc, todayStart)
	if err != nil {
		serverError(c, err)
		return
	}

	days := []historyDay{}
	totals := map[string]decimal.Decimal{}

	for _, r := range rows {
		date := r.Day.Format(time.DateOnly)
		if len(days) == 0 || days[len(days)-1].Date != date {
			days = append(days, historyDay{Date: date})
		}

		value := r.Quantity.Mul(r.Price).Round(4)
		totals[date] = totals[date].Add(value)

		d := &days[len(days)-1]
		d.Breakdown = append(d.Breakdown, historyLine{
			Symbol:     r.Symbol,
			Quantity:   r.Quantity.StringFixed(6),
			ClosePrice: r.Price.StringFixed(4),
			PriceAsOf:  r.PricedAt,
			INRValue:   value.StringFixed(4),
		})
	}
	for i := range days {
		days[i].INRValue = totals[days[i].Date].StringFixed(4)
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id": userID,
		"days":    days,
	})
}
