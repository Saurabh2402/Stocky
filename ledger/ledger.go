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

func userAccount(userID, symbol string) string {
	return "USER:" + userID + ":" + symbol
}

func poolAccount(symbol string) string {
	return "COMPANY:STOCK_POOL:" + symbol
}

// RewardEntries builds the ledger rows for rewarding qty shares at price.
func RewardEntries(userID, symbol string, qty, price, feeRate decimal.Decimal) []Entry {
	cost := price.Mul(qty).Round(4)
	fee := cost.Mul(feeRate).Round(4)

	entries := []Entry{
		{userAccount(userID, symbol), symbol, Debit, qty},
		{poolAccount(symbol), symbol, Credit, qty},
		{AccountPurchase, AssetINR, Debit, cost},
	}
	if fee.IsPositive() {
		entries = append(entries, Entry{AccountFees, AssetINR, Debit, fee})
	}
	entries = append(entries, Entry{AccountCash, AssetINR, Credit, cost.Add(fee)})

	return entries
}
