package price

import (
	"context"
	"fmt"
	"math/rand"
	"sync"

	"github.com/shopspring/decimal"
)

// Feed is where prices come from. The mock below stands in for a real
// market data API.
type Feed interface {
	Price(ctx context.Context, symbol string) (decimal.Decimal, error)
}

var basePrices = map[string]string{
	"RELIANCE":  "2900.00",
	"TCS":       "3500.00",
	"INFY":      "1550.00",
	"HDFCBANK":  "1650.00",
	"ICICIBANK": "1100.00",
	"ITC":       "430.00",
	"SBIN":      "780.00",
	"WIPRO":     "480.00",
}

// MockFeed does a small random walk around a starting price, so repeated
// calls look like a moving market.
type MockFeed struct {
	mu   sync.Mutex
	last map[string]decimal.Decimal
}

func NewMockFeed() *MockFeed {
	last := make(map[string]decimal.Decimal, len(basePrices))
	for sym, p := range basePrices {
		last[sym] = decimal.RequireFromString(p)
	}
	return &MockFeed{last: last}
}

func (m *MockFeed) Price(_ context.Context, symbol string) (decimal.Decimal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	cur, ok := m.last[symbol]
	if !ok {
		return decimal.Zero, fmt.Errorf("no mock price for %s", symbol)
	}

	// move by up to +/-2%
	step := decimal.NewFromFloat(1 + (rand.Float64()*0.04 - 0.02))
	next := cur.Mul(step).Round(4)
	if !next.IsPositive() {
		next = cur
	}
	m.last[symbol] = next
	return next, nil
}
