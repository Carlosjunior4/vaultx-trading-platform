const test = require("node:test");
const assert = require("node:assert/strict");
const createBroker = require("./server");

test("rejects invalid orders and returns the ledger balance", async (t) => {
  const calls = [];
  const server = createBroker({ post: async (path, body) => {
    calls.push(body.amount);
    return { data: { balance: 9500 } };
  }}).listen(0, "127.0.0.1");
  t.after(() => server.close());
  await require("node:events").once(server, "listening");
  const trade = (type, amount) => fetch("http://127.0.0.1:" + server.address().port + "/trade", {
    method: "POST", headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ userId: "user123", coin: "BTC", amount, type }),
  });
  assert.equal((await trade("BUY", -1)).status, 400);
  assert.equal((await trade("OTHER", 1)).status, 400);
  assert.equal((await (await trade("BUY", 0.01)).json()).details.new_balance, 9500);
  assert.equal((await trade("SELL", 0.01)).status, 200);
  assert.deepEqual(calls, [-500, 500]);
});

test("passes the order identity through and preserves conflicts", async (t) => {
  const server = createBroker({ post: async (_, body, config) => {
    assert.equal(config.headers["Idempotency-Key"], "purchase-42");
    assert.equal(body.price, 50000);
    if (body.quantity !== 0.01) throw { response: { status: 409 } };
    return { data: { balance: 9500 }, headers: { "idempotency-replayed": "true" } };
  }}).listen(0, "127.0.0.1");
  t.after(() => server.close());
  await require("node:events").once(server, "listening");
  const send = (amount, key = "purchase-42") => fetch("http://127.0.0.1:" + server.address().port + "/trade", {
    method: "POST", headers: { "Content-Type": "application/json", "Idempotency-Key": key },
    body: JSON.stringify({ userId: "user123", coin: "BTC", amount, type: "BUY" }),
  });
  assert.equal((await send(0.01)).headers.get("Idempotency-Replayed"), "true");
  assert.equal((await send(0.02)).status, 409);
  assert.equal((await send(0.01, "bad key")).status, 400);
});
