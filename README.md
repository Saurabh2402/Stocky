# Stocky

A small backend where users get shares of Indian stocks as rewards. Stocky buys the shares itself, so the user always gets the full quantity, and the fees are tracked only in the company ledger.

Written in Go with gin and logrus. Postgres database is called `assignment`.

## Running it

1. Start Postgres: `docker compose up -d`
2. Start the app: `go run .`

The app listens on `localhost:8080`. On start it creates the tables, adds a few stocks, and fetches a first set of prices. After that prices are fetched every hour.

Settings are in `.env`:

- `APP_ADDR` - where the server listens
- `DATABASE_URL` - Postgres connection string
- `FEE_RATE` - fee Stocky pays on each purchase, as a fraction (0.0025 is 0.25%)
- `TIMEZONE` - used to decide what "today" means (Asia/Kolkata)

The Postman collection is in `postman/`. To run it from the terminal: `npx newman run postman/Stocky.postman_collection.json`

Tests: `go test ./...`

## Stocks and prices

- Supported symbols: RELIANCE, TCS, INFY, HDFCBANK, ICICIBANK, ITC, SBIN, WIPRO.
- There is no real price service. A mock one moves each price randomly by up to 2% every hour.
- If a price fetch fails it is logged and the last saved price keeps being used.

## API

All amounts are strings so nothing gets rounded by JSON. Errors look like `{"error": "message"}`.

### POST /reward

```json
{
  "user_id": "u1",
  "symbol": "TCS",
  "quantity": "10",
  "rewarded_at": "2026-12-20T09:30:00+05:30",
  "idempotency_key": "onboarding-u1"
}
```

Response (201):

```json
{
  "id": 1,
  "user_id": "u1",
  "symbol": "TCS",
  "quantity": "10.000000",
  "rewarded_at": "2026-12-20T09:30:00+05:30"
}
```

- Sending the same `idempotency_key` again returns 200 with the first reward and saves nothing new.
- 400 for a missing field, a quantity that is zero, negative, above 6 decimals or above 1,000,000, and for an unknown symbol.

### GET /today-stocks/{userId}

All rewards the user got today.

```json
{
  "user_id": "u1",
  "date": "2026-12-20",
  "rewards": [
    { "id": 1, "symbol": "TCS", "quantity": "10.000000", "rewarded_at": "2026-12-20T09:30:00+05:30" }
  ]
}
```

### GET /historical-inr/{userId}

One entry for every past day (up to yesterday) that had rewards, with the INR value of that day's rewards.

```json
{
  "user_id": "u1",
  "days": [
    {
      "date": "2026-12-19",
      "inr_value": "13996.0000",
      "breakdown": [
        {
          "symbol": "TCS",
          "quantity": "4.000000",
          "close_price": "3499.0000",
          "price_as_of": "2026-12-19T23:59:59+05:30",
          "inr_value": "13996.0000"
        }
      ]
    }
  ]
}
```

- A day is valued at the last price saved before that day ended.
- If there is no price that old (the app only saves prices from the day it started), the oldest saved price is used. `price_as_of` shows which one.

### GET /stats/{userId}

```json
{
  "user_id": "u1",
  "today_shares": [ { "symbol": "TCS", "quantity": "10.000000" } ],
  "portfolio_inr_value": "35071.2080"
}
```

### GET /portfolio/{userId}

```json
{
  "user_id": "u1",
  "total_inr_value": "35071.2080",
  "holdings": [
    {
      "symbol": "TCS",
      "quantity": "10.000000",
      "price": "3507.1208",
      "price_as_of": "2026-12-20T21:41:39+05:30",
      "inr_value": "35071.2080"
    }
  ]
}
```

A user with no rewards gets empty lists and a value of 0.

## Database

Four tables, defined in `schema.sql`.

- `stocks` - symbol (primary key), name
- `rewards` - one row per reward: user, symbol, quantity, when, idempotency key (unique)
- `stock_prices` - every price we have fetched: symbol, price, time
- `ledger_entries` - the double-entry ledger

Relationships:

- a stock has many rewards
- a stock has many prices
- a reward has many ledger entries

Types: share quantities are `NUMERIC(18,6)`, prices are `NUMERIC(18,4)`. The ledger keeps shares and rupees in one `NUMERIC(18,6)` column, and rupee amounts are rounded to 4 places before they are saved.

### The ledger

Every reward writes rows that balance, separately for the shares and for the rupees. For 10 TCS at 3,500 with a 0.25% fee:

| asset | account | debit | credit |
|---|---|---|---|
| TCS | USER:u1:TCS | 10 | |
| TCS | COMPANY:STOCK_POOL:TCS | | 10 |
| INR | EXPENSE:STOCK_PURCHASE | 35,000 | |
| INR | EXPENSE:FEES | 87.5 | |
| INR | COMPANY:CASH | | 35,087.5 |

The fee is one flat rate instead of separate brokerage, STT and GST. The reward and its ledger rows are saved in one transaction, so either all of it is saved or none.

## Edge cases

Done:

- Duplicate or replayed rewards: the idempotency key is unique in the database, so ten requests at the same moment still make one reward.
- Rounding: money uses a decimal type, never floats. Each holding is rounded to 4 places and the total is the sum of those rounded values, so the numbers shown always add up.
- Price service down: the last saved price is used, and every value shows `price_as_of` so you can see how old it is.

Not built, but this is how I would do them:

- Stock splits and mergers: add a table of corporate actions and post adjusting ledger entries (for example a 1:2 split doubles the units). Old rewards are never edited.
- Delisting: mark the stock as delisted, refuse new rewards for it, and keep valuing existing holdings at the last known price.
- Refunds and adjustments: post a reversing set of ledger entries and mark the reward as reversed. Nothing is deleted.
- A flag for stale prices: right now only `price_as_of` is returned.

## Scaling

- The API keeps no state, so more copies can run behind a load balancer. Only one copy should run the hourly price job (a lock in Postgres would do).
- Holdings are added up from the rewards table on each request. With a lot of data, keep a holdings table that is updated in the same transaction as the reward.
- Latest prices could be cached in memory, since they only change once an hour.
- Reads can go to a replica. The ledger only grows, so it can be partitioned by month.
- If rewards come in very fast, put them on a queue and write the ledger in the background. The idempotency key already makes retries safe.

## Assumptions

- There are no user accounts. `user_id` is any string.
- "Today" is in the configured timezone (Asia/Kolkata by default).
- Each reward is for one stock.
