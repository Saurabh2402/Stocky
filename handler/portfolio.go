package handler

import (
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	log "github.com/sirupsen/logrus"

	"github.com/Saurabh2402/Stocky/store"
)

// start of today and start of tomorrow, in the configured timezone
func (h *Handler) today() (time.Time, time.Time) {
	now := time.Now().In(h.loc)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, h.loc)
	return start, start.AddDate(0, 0, 1)
}

func (h *Handler) TodayStocks(c *gin.Context) {
	userID := c.Param("userId")
	from, to := h.today()

	rewards, err := h.store.RewardsBetween(c.Request.Context(), userID, from, to)
	if err != nil {
		serverError(c, err)
		return
	}

	list := []gin.H{}
	for _, r := range rewards {
		list = append(list, gin.H{
			"id":          r.ID,
			"symbol":      r.Symbol,
			"quantity":    r.Quantity.StringFixed(6),
			"rewarded_at": r.RewardedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"user_id": userID,
		"date":    from.Format("2006-01-02"),
		"rewards": list,
	})
}

func (h *Handler) Stats(c *gin.Context) {
	userID := c.Param("userId")
	ctx := c.Request.Context()
	from, to := h.today()

	rewards, err := h.store.RewardsBetween(ctx, userID, from, to)
	if err != nil {
		serverError(c, err)
		return
	}
	holdings, err := h.store.Holdings(ctx, userID)
	if err != nil {
		serverError(c, err)
		return
	}

	perSymbol := map[string]decimal.Decimal{}
	for _, r := range rewards {
		perSymbol[r.Symbol] = perSymbol[r.Symbol].Add(r.Quantity)
	}
	symbols := make([]string, 0, len(perSymbol))
	for sym := range perSymbol {
		symbols = append(symbols, sym)
	}
	slices.Sort(symbols)

	today := []gin.H{}
	for _, sym := range symbols {
		today = append(today, gin.H{"symbol": sym, "quantity": perSymbol[sym].StringFixed(6)})
	}

	_, total := valueHoldings(holdings)
	c.JSON(http.StatusOK, gin.H{
		"user_id":             userID,
		"today_shares":        today,
		"portfolio_inr_value": total.StringFixed(4),
	})
}

func (h *Handler) Portfolio(c *gin.Context) {
	userID := c.Param("userId")

	holdings, err := h.store.Holdings(c.Request.Context(), userID)
	if err != nil {
		serverError(c, err)
		return
	}
	values, total := valueHoldings(holdings)

	list := []gin.H{}
	for i, hd := range holdings {
		list = append(list, gin.H{
			"symbol":      hd.Symbol,
			"quantity":    hd.Quantity.StringFixed(6),
			"price":       hd.Price.StringFixed(4),
			"price_as_of": hd.PricedAt,
			"inr_value":   values[i].StringFixed(4),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"user_id":         userID,
		"total_inr_value": total.StringFixed(4),
		"holdings":        list,
	})
}

// each holding is rounded to 4 places before adding, so the lines of a
// response always sum to its total
func valueHoldings(holdings []store.Holding) ([]decimal.Decimal, decimal.Decimal) {
	values := make([]decimal.Decimal, len(holdings))
	total := decimal.Zero
	for i, hd := range holdings {
		values[i] = hd.Quantity.Mul(hd.Price).Round(4)
		total = total.Add(values[i])
	}
	return values, total
}

func serverError(c *gin.Context, err error) {
	log.WithField("path", c.FullPath()).Errorf("%v", err)
	errorJSON(c, http.StatusInternalServerError, "something went wrong")
}
