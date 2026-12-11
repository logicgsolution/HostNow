(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s || "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  const MENU = [
    { id: "latte", label: "🧋 ลาเต้เย็น" },
    { id: "americano", label: "☕ อเมริกาโน่เย็น" },
    { id: "matcha", label: "🍵 มัทฉะลาเต้" },
    { id: "yuzu", label: "🍊 ยูซุเอสเปรสโซ" },
    { id: "croissant", label: "🥐 ครัวซองต์" },
    { id: "brownie", label: "🍫 บราวนี่" },
  ];

  let orders = []; // { record_id, session_id, data, status }
  let statusByQueue = {};
  let soldOut = {};
  let nowServing = "—";

  function ding() {
    try {
      const ctx = new (window.AudioContext || window.webkitAudioContext)();
      const osc = ctx.createOscillator();
      const gain = ctx.createGain();
      osc.type = "triangle";
      osc.frequency.setValueAtTime(740, ctx.currentTime);
      osc.frequency.exponentialRampToValueAtTime(1100, ctx.currentTime + 0.14);
      gain.gain.setValueAtTime(0.1, ctx.currentTime);
      gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + 0.3);
      osc.connect(gain).connect(ctx.destination);
      osc.start();
      osc.stop(ctx.currentTime + 0.32);
    } catch {}
  }

  async function saveStoreConfig() {
    try {
      await window.HostNow.store.set("store_config", { now_serving: nowServing, sold_out: soldOut });
    } catch {}
  }

  function renderKPIs() {
    let pending = 0;
    let done = 0;
    let revenue = 0;
    for (const o of orders) {
      const st = statusByQueue[o.data.queue_no] || "waiting";
      revenue += Number(o.data.total_baht || 0);
      if (st === "done") done++;
      else pending++;
    }
    $("kpi-serving").textContent = nowServing;
    $("kpi-pending").textContent = String(pending);
    $("kpi-done").textContent = String(done);
    $("kpi-revenue").textContent = `฿${revenue.toLocaleString()}`;
  }

  function renderOrders() {
    renderKPIs();
    const list = $("order-list");
    if (orders.length === 0) {
      list.innerHTML = `<p class="status-msg">ยังไม่มีออเดอร์ — ลองกด "เปิดแบบคนทั่วไป" เพื่อสั่งเมนูทดสอบดูได้เลยครับ</p>`;
      return;
    }
    list.innerHTML = orders.slice().reverse().map((o) => {
      const d = o.data;
      const st = statusByQueue[d.queue_no] || "waiting";
      return `
        <article class="order-card status-${st}">
          <div class="order-head">
            <div>
              <span class="order-q">${esc(d.queue_no)}</span>
              <strong style="margin-left:0.45rem;">${esc(d.customer_name)}</strong>
              <span class="order-meta"> · ${esc(d.table_no)}</span>
            </div>
            <strong>฿${d.total_baht}</strong>
          </div>
          <div class="order-items">${esc(d.items_summary)}</div>
          ${d.note ? `<div class="order-note">📝 ${esc(d.note)}</div>` : ""}
          <div class="row" style="margin-top:0.25rem;">
            <button class="btn secondary" type="button" data-q="${esc(d.queue_no)}" data-sid="${esc(o.session_id)}" data-next="preparing" ${st === "preparing" || st === "done" ? "disabled" : ""}>🔥 กำลังทำ</button>
            <button class="btn warm" type="button" data-q="${esc(d.queue_no)}" data-sid="${esc(o.session_id)}" data-next="ready" ${st === "done" ? "disabled" : ""}>🔔 เรียกคิวพร้อมเสิร์ฟ</button>
            <button class="btn live" type="button" data-q="${esc(d.queue_no)}" data-sid="${esc(o.session_id)}" data-next="done" ${st === "done" ? "disabled" : ""}>✅ เสร็จสิ้น</button>
          </div>
        </article>`;
    }).join("");
  }

  function renderStock() {
    $("stock-grid").innerHTML = MENU.map((m) => `
      <button type="button" class="stock-chip ${soldOut[m.id] ? "off" : ""}" data-stock="${m.id}">
        ${m.label} ${soldOut[m.id] ? "(หมด)" : "(พร้อมขาย)"}
      </button>
    `).join("");
  }

  async function loadOrders() {
    try {
      const page = await window.HostNow.store.get("orders", { limit: 50 });
      orders = page.records || [];
      renderOrders();
    } catch {}
  }

  async function loadNotes() {
    try {
      const page = await window.HostNow.store.get("kitchen_notes", { limit: 20 });
      const items = (page.records || []).slice().reverse();
      $("note-list").innerHTML = items.length
        ? items.map((r) => `<div class="order-card"><div class="order-items">${esc(r.data.text)}</div><div class="order-meta">${esc(r.created_at || "")}</div></div>`).join("")
        : `<p class="status-msg">ยังไม่มีโน้ตหลังบ้าน</p>`;
    } catch {}
  }

  $("order-list").addEventListener("click", async (e) => {
    const btn = e.target.closest("[data-next]");
    if (!btn) return;
    const q = btn.dataset.q;
    const sid = btn.dataset.sid;
    const next = btn.dataset.next;
    statusByQueue[q] = next;
    const found = orders.find((o) => o.data.queue_no === q);
    if (next === "ready") {
      nowServing = q;
      window.HostNow.rt.emit("queue_called", { queue_no: q });
      void saveStoreConfig();
    }
    if (sid) {
      window.HostNow.rt.sendTo(sid, "order_status", {
        ...(found?.data || {}),
        queue_no: q,
        status: next,
      });
      if (found) {
        try {
          await window.HostNow.store.set("my_orders", { ...found.data, status: next }, { sessionId: sid });
        } catch {}
      }
    }
    renderOrders();
  });

  $("stock-grid").addEventListener("click", (e) => {
    const btn = e.target.closest("[data-stock]");
    if (!btn) return;
    const id = btn.dataset.stock;
    soldOut[id] = !soldOut[id];
    renderStock();
    window.HostNow.rt.emit("menu_updated", { sold_out: soldOut });
    void saveStoreConfig();
  });

  $("note-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const text = $("note-input").value.trim();
    if (!text) return;
    await window.HostNow.store.set("kitchen_notes", { text });
    $("note-input").value = "";
    await loadNotes();
  });

  $("refresh-orders").addEventListener("click", () => void loadOrders());

  window.HostNow.rt.onStatus((s) => { $("adm-ws").textContent = s; });
  window.HostNow.rt.onPresence((p) => { $("adm-online").textContent = String(p.online ?? 0); });
  window.HostNow.rt.on("order_placed", () => {
    ding();
    void loadOrders();
  });
  window.HostNow.rt.on("call_staff", (payload, source) => {
    ding();
    const sid = source?.sessionId || "";
    $("staff-calls-card").classList.remove("hidden");
    const div = document.createElement("div");
    div.className = "order-card";
    div.innerHTML = `<div class="order-head"><strong>🔔 ${esc(payload?.name || "ลูกค้า")} (${esc(payload?.table || "-")})</strong>` +
      `<button class="btn live" type="button" style="padding:0.35rem 0.7rem;font-size:0.76rem;">ตอบรับ ✓</button></div>`;
    const btn = div.querySelector("button");
    btn.addEventListener("click", () => {
      if (sid) window.HostNow.rt.sendTo(sid, "staff_reply", { message: "พนักงานรับทราบแล้ว กำลังเดินไปที่โต๊ะครับ!" });
      div.remove();
      if (!$("staff-calls-list").children.length) $("staff-calls-card").classList.add("hidden");
    });
    $("staff-calls-list").prepend(div);
  });

  renderStock();
  void loadOrders();
  void loadNotes();
})();
