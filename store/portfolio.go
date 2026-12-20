package store

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

type Share struct {
	Symbol   string
	Quantity decimal.Decimal
}

type Holding struct {
	Share
	Price    decimal.Decimal
	PricedAt time.Time
}

// RewardsBetween lists a user's rewards with from <= rewarded_at < to.
func (s *Store) RewardsBetween(ctx context.Context, userID string, from, to time.Time) ([]Reward, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, symbol, quantity, rewarded_at, idempotency_key
		FROM rewards
		WHERE user_id = $1 AND rewarded_at >= $2 AND rewarded_at < $3
		ORDER BY rewarded_at, id`, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("list rewards: %w", err)
	}
	defer rows.Close()

	var out []Reward
	for rows.Next() {
		var r Reward
		if err := rows.Scan(&r.ID, &r.UserID, &r.Symbol, &r.Quantity, &r.RewardedAt, &r.IdempotencyKey); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SharesBetween adds up a user's rewards per symbol in the same window.
func (s *Store) SharesBetween(ctx context.Context, userID string, from, to time.Time) ([]Share, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT symbol, SUM(quantity)
		FROM rewards
		WHERE user_id = $1 AND rewarded_at >= $2 AND rewarded_at < $3
		GROUP BY symbol ORDER BY symbol`, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("sum shares: %w", err)
	}
	defer rows.Close()

	var out []Share
	for rows.Next() {
		var sh Share
		if err := rows.Scan(&sh.Symbol, &sh.Quantity); err != nil {
			return nil, err
		}
		out = append(out, sh)
	}
	return out, rows.Err()
}

// Holdings returns everything the user owns, with the latest price of each.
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
