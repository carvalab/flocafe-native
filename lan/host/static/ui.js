// One small UI for both /waiter and /kds: cookie auth, JSON functions, SSE.
// In the app this is the compiled TSX web build (H4); the transport is the same.
(function () {
  "use strict";
  const mode = document.body.dataset.mode;
  const $ = (id) => document.getElementById(id);
  const status = $("status");

  async function call(name, args) {
    const res = await fetch("/api/fn/" + name, {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-Flocafe": "1" },
      body: JSON.stringify(args || {}),
      credentials: "same-origin",
    });
    if (!res.ok) {
      let msg = String(res.status);
      try { msg = (await res.json()).error || msg; } catch (_) {}
      const err = new Error(msg);
      err.status = res.status;
      throw err;
    }
    return res.json();
  }

  function addOrder(list, order) {
    const li = document.createElement("li");
    const items = order.items.map((i) => i.qty + "× " + i.name + " ($" + (i.price_cents * i.qty / 100).toFixed(2) + ")").join(", ");
    li.textContent = order.id + " — " + items + " — $" + (order.total_cents / 100).toFixed(2);
    list.prepend(li);
  }

  async function start() {
    $("pair").hidden = true;
    $("app").hidden = true;
    try {
      await call("host.info");
    } catch (e) {
      $("pair").hidden = false;
      status.textContent = "Not paired";
      return;
    }
    $("app").hidden = false;
    status.textContent = "Connected";
    const events = new EventSource("/events", { withCredentials: true });
    events.onopen = () => { status.textContent = "Live"; };
    events.onerror = () => { status.textContent = "Reconnecting…"; };
    if (mode === "kds") {
      const list = $("orders");
      const orders = await call("orders.list", {});
      orders.forEach((o) => addOrder(list, o));
      events.addEventListener("order", (ev) => addOrder(list, JSON.parse(ev.data)));
    } else {
      const list = $("sent");
      events.addEventListener("order", (ev) => {
        const order = JSON.parse(ev.data);
        if (order.client === "browser") addOrder(list, order);
      });
      $("order-form").addEventListener("submit", async (ev) => {
        ev.preventDefault();
        $("order-err").textContent = "";
        const qty = Number($("o-qty").value);
        const price = Math.round(Number($("o-price").value) * 100);
        const id = "web-" + Date.now().toString(36) + "-" + Math.random().toString(36).slice(2, 8);
        try {
          await call("orders.create", {
            id, client: "browser",
            items: [{ name: $("o-item").value, qty, price_cents: price }],
          });
        } catch (e) {
          $("order-err").textContent = e.message;
        }
      });
    }
  }

  $("pair-form").addEventListener("submit", async (ev) => {
    ev.preventDefault();
    $("pair-err").textContent = "";
    try {
      const res = await fetch("/pair", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Flocafe": "1" },
        body: JSON.stringify({ pin: $("pair-pin").value, name: $("pair-name").value }),
        credentials: "same-origin",
      });
      if (!res.ok) throw new Error("Wrong PIN");
      await start();
    } catch (e) {
      $("pair-err").textContent = e.message;
    }
  });

  start();
})();
