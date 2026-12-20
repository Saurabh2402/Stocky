package store

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

type Holding struct {
	Symbol   string
	Quantity decimal.Decimal
	Price    decimal.Decimal
	PricedAt time.Time
}

// DayHolding is one symbol's rewards for a single past day, with the price
// that day gets valued at.
type DayHolding struct {
	Day      time.Time
	Symbol   string
	Quantity decimal.Decimal
	Price    decimal.Decimal
	PricedAt time.Time
}

// RewardsBetween returns rewards with from <= rewarded_at < to.
func (s *Store) RewardsBetween(ctx context.Context, userID string, from, to time.Time) ([]Reward, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, symbol, quantity, rewarded_at
		FROM rewards
		WHERE user_id = $1 AND rewarded_at >= $2 AND rewarded_at < $3
		ORDER BY rewarded_at, id`, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("list rewards: %w", err)
	}
	defer rows.Close()

	var out []Reward
	for rows.Next() {
		r := Reward{UserID: userID}
		if err := rows.Scan(&r.ID, &r.Symbol, &r.Quantity, &r.RewardedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Holdings is what the user owns now, each with its latest price.
func (s *Store) Holdings(ctx context.Context, userID string) ([]Holding, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT h.symbol, h.qty, p.price, p.fetched_at
		FROM (
			SELECT symbol, SUM(quantity) AS qty
			FROM rewards WHERE user_id = $1 GROUP BY symbol
		) h
		JOIN LATERAL (
			SELECT price, fetched_at FROM stock_prices
			WHERE symbol = h.symbol ORDER BY fetched_at DESC LIMIT 1
		) p ON true
		ORDER BY h.symbol`, userID)
	if err != nil {
		return nil, fmt.Errorf("holdings: %w", err)
	}
	defer rows.Close()

	var out []Holding
	for rows.Next() {
		var h Holding
		if err := rows.Scan(&h.Symbol, &h.Quantity, &h.Price, &h.PricedAt); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// PastDays groups rewards made before `before` by day and symbol. Each group
// is priced at the last price recorded by the end of that day. For days older
// than our price history, it falls back to the oldest price we have.
func (s *Store) PastDays(ctx context.Context, userID string, loc *time.Location, before time.Time) ([]DayHolding, error) {
	rows, err := s.db.QueryContext(ctx, `
		WITH d AS (
			SELECT (rewarded_at AT TIME ZONE $2)::date AS day, symbol, SUM(quantity) AS qty
			FROM rewards
			WHERE user_id = $1 AND rewarded_at < $3
			GROUP BY 1, 2
		)
		SELECT d.day, d.symbol, d.qty,
		       COALESCE(b.price, f.price), COALESCE(b.fetched_at, f.fetched_at)
		FROM d
		LEFT JOIN LATERAL (
			SELECT price, fetched_at FROM stock_prices
			WHERE symbol = d.symbol AND fetched_at < ((d.day + 1)::timestamp AT TIME ZONE $2)
			ORDER BY fetched_at DESC LIMIT 1
		) b ON true
		LEFT JOIN LATERAL (
			SELECT price, fetched_at FROM stock_prices
			WHERE symbol = d.symbol ORDER BY fetched_at LIMIT 1
		) f ON true
		WHERE COALESCE(b.price, f.price) IS NOT NULL
		ORDER BY d.day, d.symbol`, userID, loc.String(), before)
	if err != nil {
		return nil, fmt.Errorf("past days: %w", err)
	}
	defer rows.Close()

	var out []DayHolding
	for rows.Next() {
		var h DayHolding
		if err := rows.Scan(&h.Day, &h.Symbol, &h.Quantity, &h.Price, &h.PricedAt); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
