package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

var ErrNoPrice = errors.New("no price for symbol")

func (s *Store) Symbols(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT symbol FROM stocks ORDER BY symbol`)
	if err != nil {
		return nil, fmt.Errorf("list symbols: %w", err)
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var sym string
		if err := rows.Scan(&sym); err != nil {
			return nil, fmt.Errorf("scan symbol: %w", err)
		}
		out = append(out, sym)
	}
	return out, rows.Err()
}

func (s *Store) SavePrice(ctx context.Context, symbol string, price decimal.Decimal) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO stock_prices (symbol, price) VALUES ($1, $2)`, symbol, price)
	if err != nil {
		return fmt.Errorf("save price for %s: %w", symbol, err)
	}
	return nil
}

// PriceAt is the last price recorded before t, or the oldest one we have if
// nothing is that old.
func (s *Store) PriceAt(ctx context.Context, symbol string, t time.Time) (decimal.Decimal, time.Time, error) {
	var p decimal.Decimal
	var at time.Time

	err := s.db.QueryRowContext(ctx, `
		SELECT price, fetched_at FROM stock_prices
		WHERE symbol = $1 AND fetched_at < $2
		ORDER BY fetched_at DESC LIMIT 1`, symbol, t).Scan(&p, &at)
	if errors.Is(err, sql.ErrNoRows) {
		err = s.db.QueryRowContext(ctx, `
			SELECT price, fetched_at FROM stock_prices
			WHERE symbol = $1 ORDER BY fetched_at LIMIT 1`, symbol).Scan(&p, &at)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return p, at, ErrNoPrice
	}
	return p, at, err
}

// LatestPrice returns ErrNoPrice for a symbol we have never priced, which
// includes symbols that aren't in the stocks table at all.
func (s *Store) LatestPrice(ctx context.Context, symbol string) (decimal.Decimal, error) {
	var p decimal.Decimal
	err := s.db.QueryRowContext(ctx,
		`SELECT price FROM stock_prices WHERE symbol = $1 ORDER BY fetched_at DESC LIMIT 1`,
		symbol).Scan(&p)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNoPrice
	}
	if err != nil {
		return p, fmt.Errorf("latest price for %s: %w", symbol, err)
	}
	return p, nil
}
