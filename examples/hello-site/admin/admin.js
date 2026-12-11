(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s || "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  const DEFAULT_MENU = [
    { id: "latte", emoji: "🧋", name: "Iced Latte", name_th: "ลาเต้เย็น", desc: "Arabica espresso & fresh milk", desc_th: "เอสเปรสโซอาราบิก้าและนมสด", price: 65, sold_out: false },
    { id: "americano", emoji: "☕", name: "Iced Americano", name_th: "อเมริกาโน่เย็น", desc: "Medium roast, crisp finish", desc_th: "คั่วกลาง หอมเข้มสดชื่น", price: 55, sold_out: false },
    { id: "matcha", emoji: "🍵", name: "Uji Matcha Latte", name_th: "มัทฉะลาเต้", desc: "Ceremonial grade matcha", desc_th: "มัทฉะแท้จากอุจิ", price: 75, sold_out: false },
    { id: "yuzu", emoji: "🍊", name: "Yuzu Espresso", name_th: "ยูซุเอสเปรสโซ", desc: "Sparkling yuzu & espresso shot", desc_th: "ส้มยูซุโซดาและช็อตกาแฟ", price: 80, sold_out: false },
    { id: "croissant", emoji: "🥐", name: "Butter Croissant", name_th: "ครัวซองต์เนยสด", desc: "Baked warm every morning", desc_th: "อบร้อนกรอบนอกนุ่มใน", price: 60, sold_out: false },
    { id: "brownie", emoji: "🍫", name: "Fudge Brownie", name_th: "บราวนี่ช็อกโกแลต", desc: "Rich dark Belgian chocolate", desc_th: "ดาร์กช็อกโกแลตเข้มข้น", price: 55, sold_out: false },
  ];

  let shopName = "HostNow Cafe";
  let shopNotice = "สแกนสั่งเครื่องดื่มและขนมได้เลยครับ";
  let nowServing = "—";
  let shopPaused = false;
  let nextQueueNum = 1;
  let myRunId = "";
  let menu = DEFAULT_MENU.map((m) => ({ ...m }));
  let orders = [];
  let salesLog = []; // persistent records: { record_id, data: { order_id, date, queue_no, customer_name, table_no, items_summary, note, total_baht, status, session_id } }
  let syncedOrderIds = new Set();
  let statusByQueue = {};
  let activeFilter = "all";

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

  function parseQueueNum(q) {
    const m = String(q || "").match(/(\d+)$/);
    return m ? parseInt(m[1], 10) : 0;
  }

  function localDateStr(iso) {
    const d = iso ? new Date(iso) : new Date();
    if (Number.isNaN(d.getTime())) return todayStr();
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
  }

  function combinedQueueOrders() {
    // Merge current-run orders + any unfinished orders from previous runs stored in salesLog
    const byId = new Map();
    for (const entry of salesLog) {
      const d = entry.data;
      if (!d || !d.order_id) continue;
      const st = statusByQueue[d.queue_no] || d.status || "waiting";
      if (st === "waiting" || st === "preparing" || st === "ready") {
        byId.set(d.order_id, {
          record_id: d.order_id,
          session_id: d.session_id || "",
          data: d,
        });
      }
    }
    for (const o of orders) {
      byId.set(o.record_id, o);
    }
    return Array.from(byId.values()).sort((a, b) => parseQueueNum(a.data.queue_no) - parseQueueNum(b.data.queue_no));
  }

  function countPending() {
    let n = 0;
    for (const o of combinedQueueOrders()) {
      const st = statusByQueue[o.data.queue_no] || "waiting";
      if (st === "waiting" || st === "preparing") n++;
    }
    return n;
  }

  function renderPauseBtn() {
    const btn = $("toggle-pause-btn");
    btn.textContent = shopPaused ? "⏸️ พักรับออเดอร์อยู่" : "🟢 เปิดรับออเดอร์";
    btn.className = "pill btn-pill " + (shopPaused ? "" : "live");
    btn.style.color = shopPaused ? "#b45309" : "";
    btn.style.background = shopPaused ? "#fffbeb" : "";
    btn.style.borderColor = shopPaused ? "#fde68a" : "";
  }

  async function saveAndBroadcastConfig() {
    const payload = {
      run_id: myRunId,
      shop_name: shopName,
      shop_notice: shopNotice,
      now_serving: nowServing,
      shop_paused: shopPaused,
      next_queue: nextQueueNum,
      pending_count: countPending(),
      status_map: statusByQueue,
      menu,
    };
    await window.HostNow.store.set("store_config", payload);
    window.HostNow.rt.emit("menu_updated", payload);
  }

  async function loadConfig() {
    try {
      const page = await window.HostNow.store.get("store_config", { limit: 50 });
      const cfg = page.records?.[page.records.length - 1]?.data;
      if (cfg) {
        if (cfg.shop_name) shopName = cfg.shop_name;
        if (cfg.shop_notice) shopNotice = cfg.shop_notice;
        if (typeof cfg.shop_paused === "boolean") shopPaused = cfg.shop_paused;
        if (typeof cfg.next_queue === "number" && cfg.next_queue >= 1) nextQueueNum = cfg.next_queue;
        if (Array.isArray(cfg.menu) && cfg.menu.length > 0) menu = cfg.menu.map((m) => ({ ...m }));
        if (cfg.status_map && typeof cfg.status_map === "object") statusByQueue = { ...cfg.status_map };
        if (!myRunId || cfg.run_id === myRunId) {
          if (cfg.now_serving) nowServing = cfg.now_serving;
        } else {
          nowServing = "—";
        }
      }
    } catch {}
    $("adm-title").textContent = `${shopName} · Admin`;
    $("inp-shop-name").value = shopName;
    $("inp-shop-notice").value = shopNotice;
    renderPauseBtn();
    renderMenuAdmin();
    renderOrders();
  }

  function renderKPIs() {
    let pending = 0;
    let ready = 0;
    let revenue = 0;
    for (const o of combinedQueueOrders()) {
      const st = statusByQueue[o.data.queue_no] || "waiting";
      if (st !== "cancelled") revenue += Number(o.data.total_baht || 0);
      if (st === "waiting" || st === "preparing") pending++;
      else if (st === "ready") ready++;
    }
    $("kpi-serving").textContent = nowServing;
    $("kpi-pending").textContent = String(pending);
    $("kpi-ready").textContent = String(ready);
    $("kpi-revenue").textContent = `฿${revenue.toLocaleString()}`;
  }

  const STATUS_LABELS = {
    waiting: "รอทำ",
    preparing: "กำลังทำ 🔥",
    ready: "พร้อมเสิร์ฟ 🔔",
    done: "เสร็จสิ้น ✓",
    cancelled: "ยกเลิกแล้ว ✕",
  };

  function renderOrders() {
    renderKPIs();
    const allQ = combinedQueueOrders();
    const list = $("order-list");
    const filtered = allQ.filter((o) => {
      const st = statusByQueue[o.data.queue_no] || "waiting";
      if (activeFilter === "all") return st !== "cancelled";
      return st === activeFilter;
    });
    if (filtered.length === 0) {
      list.innerHTML = `<p class="status-msg">${allQ.length === 0 ? 'ยังไม่มีออเดอร์ — ลองกด "เปิดแบบคนทั่วไป" เพื่อสั่งเมนูทดสอบดูได้เลยครับ' : "ไม่มีออเดอร์ในสถานะนี้"}</p>`;
      return;
    }
    list.innerHTML = filtered.map((o) => {
      const d = o.data;
      const st = statusByQueue[d.queue_no] || "waiting";
      const closed = st === "done" || st === "cancelled";
      return `
        <article class="order-card status-${st}">
          <div class="order-head">
            <div>
              <span class="order-q">${esc(d.queue_no)}</span>
              <strong style="margin-left:0.45rem;">${esc(d.customer_name)}</strong>
              <span class="order-meta"> · ${esc(d.table_no || "Takeaway")}</span>
            </div>
            <div class="row">
              <span class="badge-st badge-${st}">${STATUS_LABELS[st] || st}</span>
              <strong>฿${d.total_baht}</strong>
            </div>
          </div>
          <div class="order-items">${esc(d.items_summary)}</div>
          ${d.note ? `<div class="order-note">📝 ${esc(d.note)}</div>` : ""}
          <div class="row" style="margin-top:0.25rem;">
            <button class="btn secondary sm" type="button" data-q="${esc(d.queue_no)}" data-sid="${esc(o.session_id || "")}" data-next="preparing" ${st === "preparing" || closed ? "disabled" : ""}>🔥 รับทำ</button>
            <button class="btn warm sm" type="button" data-q="${esc(d.queue_no)}" data-sid="${esc(o.session_id || "")}" data-next="ready" ${closed ? "disabled" : ""}>🔔 เรียกคิวพร้อมเสิร์ฟ</button>
            <button class="btn live sm" type="button" data-q="${esc(d.queue_no)}" data-sid="${esc(o.session_id || "")}" data-next="done" ${closed ? "disabled" : ""}>✅ เสร็จสิ้น</button>
            <button class="btn danger sm" type="button" data-q="${esc(d.queue_no)}" data-sid="${esc(o.session_id || "")}" data-next="cancelled" ${closed ? "disabled" : ""}>❌ ยกเลิก</button>
          </div>
        </article>`;
    }).join("");
  }

  function renderMenuAdmin() {
    $("menu-count").textContent = String(menu.length);
    $("menu-admin-list").innerHTML = menu.map((m) => `
      <div class="menu-admin-row ${m.sold_out ? "off" : ""}">
        <div>
          <strong>${esc(m.emoji || "☕")} ${esc(m.name_th)}</strong>
          <span class="order-meta"> (${esc(m.name)}) · <strong style="color:#b45309;">฿${Number(m.price)}</strong></span>
          <div class="order-meta">${esc(m.desc_th || m.desc || "")}</div>
        </div>
        <div class="row">
          <button class="btn secondary sm" type="button" data-mact="toggle" data-mid="${esc(m.id)}">${m.sold_out ? "เปิดขาย" : "ตั้งหมด"}</button>
          <button class="btn secondary sm" type="button" data-mact="edit" data-mid="${esc(m.id)}">✏️ แก้ไข</button>
          <button class="btn danger sm" type="button" data-mact="delete" data-mid="${esc(m.id)}">ลบ</button>
        </div>
      </div>
    `).join("");
  }

  function resetMenuForm() {
    $("inp-m-id").value = "";
    $("inp-m-emoji").value = "🥤";
    $("inp-m-name-th").value = "";
    $("inp-m-name-en").value = "";
    $("inp-m-price").value = "";
    $("inp-m-desc").value = "";
    $("menu-form-title").textContent = "➕ เพิ่มเมนูใหม่";
    $("menu-submit-btn").textContent = "บันทึกเมนู";
    $("menu-cancel-edit").classList.add("hidden");
  }

  // Tab navigation
  document.querySelectorAll(".nav-tab").forEach((tab) => {
    tab.addEventListener("click", () => {
      const target = tab.dataset.tab;
      document.querySelectorAll(".nav-tab").forEach((t) => t.classList.toggle("active", t === tab));
      $("tab-queue").classList.toggle("hidden", target !== "queue");
      $("tab-menu").classList.toggle("hidden", target !== "menu");
      $("tab-notes").classList.toggle("hidden", target !== "notes");
    });
  });

  // Order status filters
  $("order-filters").addEventListener("click", (e) => {
    const chip = e.target.closest("[data-filter]");
    if (!chip) return;
    activeFilter = chip.dataset.filter;
    $("order-filters").querySelectorAll(".filter-chip").forEach((c) => c.classList.toggle("active", c === chip));
    renderOrders();
  });

  // Shop info save
  $("shop-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    shopName = $("inp-shop-name").value.trim() || "HostNow Cafe";
    shopNotice = $("inp-shop-notice").value.trim();
    $("adm-title").textContent = `${shopName} · Admin`;
    try {
      await saveAndBroadcastConfig();
      $("shop-status").textContent = "บันทึกข้อมูลร้านและอัปเดตหน้าจอลูกค้าทุกเครื่องแล้ว ✓";
    } catch (err) {
      $("shop-status").textContent = err.message;
    }
  });

  // Menu add / edit save
  $("menu-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const editId = $("inp-m-id").value.trim();
    const item = {
      id: editId || ("item-" + Date.now()),
      emoji: $("inp-m-emoji").value.trim() || "🥤",
      name_th: $("inp-m-name-th").value.trim(),
      name: $("inp-m-name-en").value.trim() || $("inp-m-name-th").value.trim(),
      price: Math.max(1, parseInt($("inp-m-price").value, 10) || 1),
      desc_th: $("inp-m-desc").value.trim(),
      desc: $("inp-m-desc").value.trim(),
      sold_out: false,
    };
    if (editId) {
      menu = menu.map((m) => (m.id === editId ? { ...item, sold_out: m.sold_out } : m));
    } else {
      menu.push(item);
    }
    try {
      await saveAndBroadcastConfig();
      renderMenuAdmin();
      resetMenuForm();
      $("menu-status").textContent = editId ? "อัปเดตเมนูและส่งไปยังมือถือลูกค้าแล้ว ✓" : "เพิ่มเมนูใหม่และส่งไปยังมือถือลูกค้าแล้ว ✓";
    } catch (err) {
      $("menu-status").textContent = err.message;
    }
  });

  $("menu-cancel-edit").addEventListener("click", resetMenuForm);

  // Menu row actions (toggle stock / edit / delete)
  $("menu-admin-list").addEventListener("click", async (e) => {
    const btn = e.target.closest("[data-mact]");
    if (!btn) return;
    const act = btn.dataset.mact;
    const id = btn.dataset.mid;
    const target = menu.find((m) => m.id === id);
    if (!target) return;
    if (act === "edit") {
      $("inp-m-id").value = target.id;
      $("inp-m-emoji").value = target.emoji || "☕";
      $("inp-m-name-th").value = target.name_th || "";
      $("inp-m-name-en").value = target.name || "";
      $("inp-m-price").value = String(target.price || 50);
      $("inp-m-desc").value = target.desc_th || target.desc || "";
      $("menu-form-title").textContent = `✏️ แก้ไขเมนู: ${target.name_th}`;
      $("menu-submit-btn").textContent = "บันทึกการแก้ไข";
      $("menu-cancel-edit").classList.remove("hidden");
      $("inp-m-name-th").focus();
      return;
    }
    if (act === "toggle") {
      target.sold_out = !target.sold_out;
    } else if (act === "delete") {
      if (menu.length <= 1) {
        $("menu-status").textContent = "ต้องเหลือเมนูอย่างน้อย 1 รายการ";
        return;
      }
      menu = menu.filter((m) => m.id !== id);
    }
    try {
      await saveAndBroadcastConfig();
      renderMenuAdmin();
      $("menu-status").textContent = "อัปเดตรายการเมนูแล้ว ✓";
    } catch (err) {
      $("menu-status").textContent = err.message;
    }
  });

  function todayStr() {
    const d = new Date();
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
  }

  function activeSalesItems() {
    return salesLog
      .map((entry) => entry.data)
      .filter((r) => r && (statusByQueue[r.queue_no] || r.status) !== "cancelled");
  }

  function renderDailyReport() {
    const today = todayStr();
    const validSales = activeSalesItems();
    const byDay = {};
    let allRev = 0;
    for (const r of validSales) {
      const day = r.date || today;
      if (!byDay[day]) byDay[day] = { count: 0, revenue: 0 };
      byDay[day].count++;
      byDay[day].revenue += Number(r.total_baht || 0);
      allRev += Number(r.total_baht || 0);
    }
    const tStats = byDay[today] || { count: 0, revenue: 0 };
    $("rep-today-rev").textContent = `฿${tStats.revenue.toLocaleString()}`;
    $("rep-today-cnt").textContent = String(tStats.count);
    $("rep-all-rev").textContent = `฿${allRev.toLocaleString()}`;
    const days = Object.keys(byDay).sort().reverse();
    const sel = $("rep-date-filter");
    const prevSel = sel.value || "all";
    sel.innerHTML = `<option value="all">ทุกวัน (${validSales.length})</option>` +
      days.map((d) => `<option value="${esc(d)}">${esc(d)}${d === today ? " (วันนี้)" : ""} (${byDay[d].count})</option>`).join("");
    if (days.includes(prevSel)) sel.value = prevSel;

    $("daily-report-list").innerHTML = days.length
      ? days.map((day) => `
          <div class="menu-admin-row">
            <strong>📅 ${esc(day)}${day === today ? " (วันนี้)" : ""}</strong>
            <span>${byDay[day].count} ออเดอร์ · <strong style="color:#059669;">฿${byDay[day].revenue.toLocaleString()}</strong></span>
          </div>`).join("")
      : `<p class="status-msg">ยังไม่มีประวัติยอดขาย</p>`;

    renderSalesHistory();
  }

  function filteredSales() {
    const chosen = $("rep-date-filter")?.value || "all";
    const valid = activeSalesItems();
    return chosen === "all" ? valid : valid.filter((r) => (r.date || todayStr()) === chosen);
  }

  function renderSalesHistory() {
    const rows = filteredSales().slice().reverse();
    $("rep-history-cnt").textContent = String(rows.length);
    $("sales-history-list").innerHTML = rows.length
      ? rows.map((r) => `
          <div class="menu-admin-row">
            <div>
              <strong>${esc(r.queue_no)} · ${esc(r.customer_name || "ลูกค้า")}</strong>
              <span class="order-meta"> · 📅 ${esc(r.date || "")}</span>
              <div class="order-meta">${esc(r.items_summary || "")}</div>
            </div>
            <strong style="color:#059669;">฿${Number(r.total_baht || 0).toLocaleString()}</strong>
          </div>`).join("")
      : `<p class="status-msg">ยังไม่มีรายการออเดอร์ย้อนหลัง</p>`;
  }

  async function loadSalesLog() {
    try {
      const page = await window.HostNow.store.get("sales_log", { limit: 50 });
      salesLog = (page.records || []).filter((r) => r && r.data);
      syncedOrderIds = new Set(salesLog.map((s) => s.data.order_id).filter(Boolean));
      for (const s of salesLog) {
        const n = parseQueueNum(s.data.queue_no);
        if (n >= nextQueueNum) nextQueueNum = n + 1;
      }
      renderDailyReport();
      renderOrders();
    } catch {}
  }

  async function syncOrdersToSalesLog() {
    let added = false;
    for (const o of orders) {
      const n = parseQueueNum(o.data.queue_no);
      if (n >= nextQueueNum) nextQueueNum = n + 1;
      if (!o.record_id || syncedOrderIds.has(o.record_id)) continue;
      const entry = {
        order_id: o.record_id,
        session_id: o.session_id || "",
        date: localDateStr(o.created_at),
        queue_no: o.data.queue_no,
        customer_name: o.data.customer_name,
        table_no: o.data.table_no || "Takeaway",
        items_summary: o.data.items_summary,
        note: o.data.note || "",
        total_baht: Number(o.data.total_baht || 0),
        status: statusByQueue[o.data.queue_no] || "waiting",
      };
      try {
        const res = await window.HostNow.store.set("sales_log", entry);
        syncedOrderIds.add(o.record_id);
        salesLog.push({ record_id: res.record_id, data: entry });
        added = true;
      } catch {}
    }
    if (added) {
      renderDailyReport();
      void saveAndBroadcastConfig();
    }
  }

  async function loadOrders() {
    try {
      const page = await window.HostNow.store.get("orders", { limit: 50 });
      orders = page.records || [];
      renderOrders();
      await syncOrdersToSalesLog();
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
    const found = combinedQueueOrders().find((o) => o.data.queue_no === q);
    if (next === "ready") {
      nowServing = q;
      window.HostNow.rt.emit("queue_called", { queue_no: q });
    }
    void saveAndBroadcastConfig();
    renderDailyReport();
    if (sid) {
      window.HostNow.rt.sendTo(sid, "order_status", { ...(found?.data || {}), queue_no: q, status: next });
      if (found) {
        try {
          await window.HostNow.store.set("my_orders", { ...found.data, status: next }, { sessionId: sid });
        } catch {}
      }
    }
    renderOrders();
  });

  $("note-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const text = $("note-input").value.trim();
    if (!text) return;
    await window.HostNow.store.set("kitchen_notes", { text });
    $("note-input").value = "";
    await loadNotes();
  });

  $("toggle-pause-btn").addEventListener("click", () => {
    shopPaused = !shopPaused;
    renderPauseBtn();
    void saveAndBroadcastConfig();
  });

  $("refresh-orders").addEventListener("click", () => void loadOrders());

  window.HostNow.rt.onStatus((info) => {
    const st = typeof info === "string" ? info : info?.state;
    $("adm-ws").textContent = st === "connected" ? "เชื่อมต่อสด ✓" : "กำลังเชื่อมต่อ…";
  });
  window.HostNow.rt.onPresence((count) => {
    const n = typeof count === "number" ? count : (count?.online ?? 0);
    $("adm-online").textContent = String(n);
  });
  window.HostNow.rt.on("order_placed", () => { ding(); void loadOrders(); });
  window.HostNow.rt.on("call_staff", (payload, source) => {
    ding();
    const sid = source?.sessionId || "";
    $("staff-calls-card").classList.remove("hidden");
    const div = document.createElement("div");
    div.className = "order-card";
    div.innerHTML = `<div class="order-head"><strong>🔔 ${esc(payload?.name || "ลูกค้า")} (${esc(payload?.table || "-")})</strong>` +
      `<button class="btn live sm" type="button">ตอบรับ ✓</button></div>`;
    div.querySelector("button").addEventListener("click", () => {
      if (sid) window.HostNow.rt.sendTo(sid, "staff_reply", { message: "พนักงานรับทราบแล้ว กำลังเดินไปที่โต๊ะครับ!" });
      div.remove();
      if (!$("staff-calls-list").children.length) $("staff-calls-card").classList.add("hidden");
    });
    $("staff-calls-list").prepend(div);
  });

  $("rep-date-filter").addEventListener("change", renderSalesHistory);

  $("export-sales-csv").addEventListener("click", () => {
    const list = filteredSales();
    if (list.length === 0) {
      $("rep-csv-status").textContent = "ยังไม่มีรายการสำหรับส่งออก CSV";
      return;
    }
    const safe = (v) => {
      let s = String(v ?? "");
      if (/^[=+\-@\t\r]/.test(s)) s = "'" + s;
      return `"${s.replace(/"/g, '""')}"`;
    };
    const rows = [["Date", "Queue", "Customer", "Items", "Total_THB"].join(",")];
    for (const r of list) {
      rows.push([r.date, r.queue_no, r.customer_name, r.items_summary, r.total_baht].map(safe).join(","));
    }
    const blob = new Blob(["\uFEFF" + rows.join("\r\n")], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    const tag = $("rep-date-filter").value === "all" ? todayStr() : $("rep-date-filter").value;
    a.download = `hostnow-cafe-sales-${tag}.csv`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
    $("rep-csv-status").textContent = `ดาวน์โหลดไฟล์ hostnow-cafe-sales-${tag}.csv (${list.length} รายการ) เรียบร้อยแล้ว ✓`;
  });

  window.HostNow.rt.connect();
  fetch("/_hostnow/api/session").then((r) => r.json()).then(async (s) => {
    myRunId = s.run_id || "";
    await loadConfig();
    await loadSalesLog();
    await loadOrders();
    await loadNotes();
  }).catch(async () => {
    await loadConfig();
    await loadSalesLog();
    await loadOrders();
    await loadNotes();
  });
  setInterval(() => { void loadOrders(); }, 4000);
})();
