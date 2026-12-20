CREATE TABLE IF NOT EXISTS stocks (
    symbol TEXT PRIMARY KEY,
    name   TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS rewards (
    id              BIGSERIAL PRIMARY KEY,
    user_id         TEXT NOT NULL,
    symbol          TEXT NOT NULL REFERENCES stocks (symbol),
    quantity        NUMERIC(18, 6) NOT NULL CHECK (quantity > 0),
    rewarded_at     TIMESTAMPTZ NOT NULL,
    idempotency_key TEXT NOT NULL UNIQUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS rewards_user_time_idx ON rewards (user_id, rewarded_at);

CREATE TABLE IF NOT EXISTS stock_prices (
    symbol     TEXT NOT NULL REFERENCES stocks (symbol),
    price      NUMERIC(18, 4) NOT NULL CHECK (price > 0),
    fetched_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (symbol, fetched_at)
);

-- amount holds share units (6 dp) or INR (rounded to 4 dp before insert)
CREATE TABLE IF NOT EXISTS ledger_entries (
    id         BIGSERIAL PRIMARY KEY,
    reward_id  BIGINT NOT NULL REFERENCES rewards (id),
    account    TEXT NOT NULL,
    asset      TEXT NOT NULL,
    direction  TEXT NOT NULL CHECK (direction IN ('DEBIT', 'CREDIT')),
    amount     NUMERIC(18, 6) NOT NULL CHECK (amount >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS ledger_reward_idx ON ledger_entries (reward_id);
CREATE INDEX IF NOT EXISTS ledger_account_idx ON ledger_entries (account);

INSERT INTO stocks (symbol, name) VALUES
    ('RELIANCE',  'Reliance Industries'),
    ('TCS',       'Tata Consultancy Services'),
    ('INFY',      'Infosys'),
    ('HDFCBANK',  'HDFC Bank'),
    ('ICICIBANK', 'ICICI Bank'),
    ('ITC',       'ITC Limited'),
    ('SBIN',      'State Bank of India'),
    ('WIPRO',     'Wipro')
ON CONFLICT (symbol) DO NOTHING;
