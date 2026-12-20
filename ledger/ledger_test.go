package ledger

import (
	"testing"

	"github.com/shopspring/decimal"
)

func d(s string) decimal.Decimal {
	return decimal.RequireFromString(s)
}

func find(entries []Entry, account string) (Entry, bool) {
	for _, e := range entries {
		if e.Account == account {
			return e, true
		}
	}
	return Entry{}, false
}

// debits minus credits must be zero for every asset
func balanced(entries []Entry) bool {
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

func TestRewardEntries(t *testing.T) {
	tests := []struct {
		name               string
		qty, price, rate   string
		wantCost, wantFee  string
		wantCash           string
		wantFeeEntryAbsent bool
	}{
		{"whole shares", "10", "3500", "0.0025", "35000", "87.5", "35087.5", false},
		{"fractional shares", "0.333333", "1234.5678", "0.0025", "411.5222", "1.0288", "412.551", false},
		// 0.5 * 0.0003 = 0.00015 sits exactly on the rounding edge
		{"fee rounds half up", "1", "0.5", "0.0003", "0.5", "0.0002", "0.5002", false},
		{"no fee", "2", "100", "0", "200", "0", "200", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			entries := RewardEntries("u1", "TCS", d(tc.qty), d(tc.price), d(tc.rate))

			if !balanced(entries) {
				t.Fatalf("entries are not balanced: %+v", entries)
			}

			cost, _ := find(entries, AccountPurchase)
			if !cost.Amount.Equal(d(tc.wantCost)) {
				t.Errorf("cost = %s, want %s", cost.Amount, tc.wantCost)
			}

			fee, ok := find(entries, AccountFees)
			if tc.wantFeeEntryAbsent {
				if ok {
					t.Errorf("expected no fee entry, got %s", fee.Amount)
				}
			} else if !fee.Amount.Equal(d(tc.wantFee)) {
				t.Errorf("fee = %s, want %s", fee.Amount, tc.wantFee)
			}

			cash, _ := find(entries, AccountCash)
			if !cash.Amount.Equal(d(tc.wantCash)) {
				t.Errorf("cash = %s, want %s", cash.Amount, tc.wantCash)
			}

			user, _ := find(entries, userAccount("u1", "TCS"))
			if !user.Amount.Equal(d(tc.qty)) {
				t.Errorf("user got %s shares, want the full %s", user.Amount, tc.qty)
			}
		})
	}
}
