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
