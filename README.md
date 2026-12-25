# VaultX · Trade settlement simulator

A Node.js broker translates a crypto order into a signed dollar amount. A Go ledger decides whether the wallet can cover it. Two simultaneous purchases can compete for the same balance, so checking funds and recording a debit happen under one lock.

[Interactive browser simulation](https://raw.githack.com/Carlosjunior4/vaultx-trading-platform/portfolio-review/docs/index.html) · [CI runs](https://github.com/Carlosjunior4/vaultx-trading-platform/actions/workflows/ci.yml) · [Tests](main_test.go) · [Broker](vault-broker/server.js)

```mermaid
sequenceDiagram
    Client->>Broker: BUY 0.01 BTC
    Broker->>Broker: Quote at USD 50,000
    Broker->>Ledger: Debit USD 500
    Ledger-->>Broker: balance = 9500
    Broker-->>Client: EXECUTED, new_balance = 9500
```

## Run a trade

Use Go 1.24.2+ and Node.js 22. Start the ledger with `go run .` and run `cd vault-broker && npm ci && npm start` in a second terminal. In a third terminal run the following commands.

```bash
curl -s http://127.0.0.1:4000/trade \
  -H 'Content-Type: application/json' \
  -d '{"userId":"user123","coin":"BTC","amount":0.01,"type":"BUY"}'
curl -s http://127.0.0.1:3001/balance/user123
```

On a fresh start the wallet holds $10,000. The example leaves $9,500. Repeat with 1 BTC to trigger an overdraft rejection. Read the wallet again to verify the balance stayed unchanged.

## Engineering decisions

- Fixed demo quotes make tests reproducible. BTC is $50,000 and ETH is $2,500. Set `MARKET_URL` for a service exposing `GET /price/{symbol}` with a numeric `price` field.
- The broker rounds the trade value to cents. The ledger rejects fractional cents and copies the wallet before serializing a read.
- Run `go test -race ./...` and `npm --prefix vault-broker test` after installing dependencies. The concurrent test spends $7,500 twice and expects only one debit to succeed.

## Scope

This is an in-memory cash settlement exercise. SELL credits cash without tracking asset ownership. Restarting clears balances. Authentication, durable storage and idempotent retries are outside this demo. Keep both services local.
