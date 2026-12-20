package ledger

import (
	"github.com/shopspring/decimal"
)

const (
	Debit  = "DEBIT"
	Credit = "CREDIT"

	AssetINR = "INR"

	AccountCash     = "COMPANY:CASH"
	AccountPurchase = "EXPENSE:STOCK_PURCHASE"
	AccountFees     = "EXPENSE:FEES"
)

type Entry struct {
	Account   string
	Asset     string
	Direction string
	Amount    decimal.Decimal
}

func UserAccount(userID, symbol string) string {
	return "USER:" + userID + ":" + symbol
}

func PoolAccount(symbol string) string {
	return "COMPANY:STOCK_POOL:" + symbol
}

// RewardEntries builds the ledger rows for giving a user qty shares when the
// market price is price. The user gets the full quantity; the purchase cost
// and the fee are paid out of company cash.
func RewardEntries(userID, symbol string, qty, price, feeRate decimal.Decimal) []Entry {
	cost := price.Mul(qty).Round(4)
	fee := cost.Mul(feeRate).Round(4)

	entries := []Entry{
		{UserAccount(userID, symbol), symbol, Debit, qty},
		{PoolAccount(symbol), symbol, Credit, qty},
		{AccountPurchase, AssetINR, Debit, cost},
	}
	if fee.IsPositive() {
		entries = append(entries, Entry{AccountFees, AssetINR, Debit, fee})
	}
	entries = append(entries, Entry{AccountCash, AssetINR, Credit, cost.Add(fee)})

	return entries
}

// Balanced reports whether debits equal credits for every asset.
func Balanced(entries []Entry) bool {
	net := map[string]decimal.Decimal{}
	for _, e := range entries {
		if e.Direction == Debit {
			net[e.Asset] = net[e.Asset].Add(e.Amount)
		} else {
			net[e.Asset] = net[e.Asset].Sub(e.Amount)
		}
	}
	for _, v := range net {
		if !v.IsZero() {
			return false
		}
	}
	return true
}
