const express = require("express");
const axios = require("axios");

const quotes = new Map([["BTC", 50000], ["ETH", 2500]]);

function createBroker(ledger = axios.create({
  baseURL: process.env.LEDGER_URL || "http://127.0.0.1:3001",
  timeout: 3000,
})) {
  const app = express();
  app.use(express.json());
  app.post("/trade", async (req, res) => {
    const { userId, coin, amount, type } = req.body || {};
    const symbol = typeof coin === "string" ? coin.toUpperCase() : "";
    if (!["BUY", "SELL"].includes(type) || !quotes.has(symbol) ||
        !Number.isFinite(amount) || amount <= 0 || typeof userId !== "string" || !userId.trim()) {
      return res.status(400).json({ error: "Invalid trade" });
    }

    const key = req.get("Idempotency-Key");
    if (key !== undefined && !/^[!-~]{1,128}$/.test(key)) {
      return res.status(400).json({ error: "Invalid idempotency key" });
    }
    try {
      const price = process.env.MARKET_URL
        ? (await axios.get(`${process.env.MARKET_URL}/price/${symbol}`, { timeout: 3000 })).data.price
        : quotes.get(symbol);
      if (!Number.isFinite(price) || price <= 0) throw new Error("Invalid quote");
      const cents = Math.round(price * amount * 100);
      if (!Number.isSafeInteger(cents) || cents < 1 || cents > 1e12) {
        return res.status(400).json({ error: "Trade outside settlement range" });
      }
      const { data, headers } = await ledger.post("/transaction", {
        user_id: userId,
        amount: type === "BUY" ? -cents / 100 : cents / 100,
        type: `TRADE_${type}_${symbol}`,
        quantity: amount,
        price,
      }, key ? { headers: { "Idempotency-Key": key } } : {});
      if (headers?.["idempotency-replayed"] === "true") res.set("Idempotency-Replayed", "true");
      return res.json({ status: "EXECUTED", details: {
        coin: symbol, amount, price_at_execution: price,
        total_value: cents / 100, new_balance: data.balance,
      } });
    } catch (error) {
      if ([400, 404, 409].includes(error.response?.status)) {
        return res.status(error.response.status).json({ error: "Trade rejected", reason: error.response.data });
      }
      return res.status(502).json({ error: "Trading service unavailable" });
    }
  });
  return app;
}

if (require.main === module) createBroker().listen(4000, "127.0.0.1");
module.exports = createBroker;
