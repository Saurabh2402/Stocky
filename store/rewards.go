package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"github.com/Saurabh2402/Stocky/ledger"
)

type Reward struct {
	ID             int64
	UserID         string
	Symbol         string
	Quantity       decimal.Decimal
	RewardedAt     time.Time
	IdempotencyKey string
}

// CreateReward returns false if the key was used before,
// along with the reward saved the first time.
func (s *Store) CreateReward(ctx context.Context, r Reward, feeRate decimal.Decimal) (Reward, bool, error) {
	price, err := s.LatestPrice(ctx, r.Symbol)
	if err != nil {
		return r, false, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return r, false, err
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `
		INSERT INTO rewards (user_id, symbol, quantity, rewarded_at, idempotency_key)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (idempotency_key) DO NOTHING
		RETURNING id`,
		r.UserID, r.Symbol, r.Quantity, r.RewardedAt, r.IdempotencyKey).Scan(&r.ID)
	if errors.Is(err, sql.ErrNoRows) {
		// seen this key already
		old, err := s.rewardByKey(ctx, r.IdempotencyKey)
		return old, false, err
	}
	if err != nil {
		return r, false, fmt.Errorf("insert reward: %w", err)
	}

	entries := ledger.RewardEntries(r.UserID, r.Symbol, r.Quantity, price, feeRate)
	if !ledger.Balanced(entries) {
		return r, false, fmt.Errorf("ledger entries for reward %d don't balance", r.ID)
	}

	for _, e := range entries {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO ledger_entries (reward_id, account, asset, direction, amount)
			VALUES ($1, $2, $3, $4, $5)`,
			r.ID, e.Account, e.Asset, e.Direction, e.Amount)
		if err != nil {
			return r, false, err
		}
	}

	if err := tx.Commit(); err != nil {
		return r, false, err
	}
	return r, true, nil
}

func (s *Store) rewardByKey(ctx context.Context, key string) (Reward, error) {
	var r Reward
	err := s.db.QueryRowContext(ctx, `
		SELECT id, user_id, symbol, quantity, rewarded_at, idempotency_key
		FROM rewards WHERE idempotency_key = $1`, key).
		Scan(&r.ID, &r.UserID, &r.Symbol, &r.Quantity, &r.RewardedAt, &r.IdempotencyKey)
	return r, err
}
