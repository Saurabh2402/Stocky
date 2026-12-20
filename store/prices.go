package store

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"
)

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
