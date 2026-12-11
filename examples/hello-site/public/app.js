(() => {
  const $ = (id) => document.getElementById(id);
  const DEFAULT_MENU = [
    { id: "latte", emoji: "🧋", name: "Iced Latte", name_th: "ลาเต้เย็น", desc: "Arabica espresso & fresh milk", desc_th: "เอสเปรสโซอาราบิก้าและนมสด", price: 65, sold_out: false },
    { id: "americano", emoji: "☕", name: "Iced Americano", name_th: "อเมริกาโน่เย็น", desc: "Medium roast, crisp finish", desc_th: "คั่วกลาง หอมเข้มสดชื่น", price: 55, sold_out: false },
    { id: "matcha", emoji: "🍵", name: "Uji Matcha Latte", name_th: "มัทฉะลาเต้", desc: "Ceremonial grade matcha", desc_th: "มัทฉะแท้จากอุจิ", price: 75, sold_out: false },
    { id: "yuzu", emoji: "🍊", name: "Yuzu Espresso", name_th: "ยูซุเอสเปรสโซ", desc: "Sparkling yuzu & espresso shot", desc_th: "ส้มยูซุโซดาและช็อตกาแฟ", price: 80, sold_out: false },
    { id: "croissant", emoji: "🥐", name: "Butter Croissant", name_th: "ครัวซองต์เนยสด", desc: "Baked warm every morning", desc_th: "อบร้อนกรอบนอกนุ่มใน", price: 60, sold_out: false },
    { id: "brownie", emoji: "🍫", name: "Fudge Brownie", name_th: "บราวนี่ช็อกโกแลต", desc: "Rich dark Belgian chocolate", desc_th: "ดาร์กช็อกโกแลตเข้มข้น", price: 55, sold_out: false },
  ];

  let lang = "th";
  let menu = DEFAULT_MENU.map((m) => ({ ...m }));
  let cart = {};
  let myTicket = null;
  let mySessionId = "";
  let myRunId = "";
  let shopPaused = false;
  let pendingCount = 0;
  let nextQueueNum = 1;

  const t = (en, th) => (lang === "th" ? th : en);
  const esc = (s) => String(s || "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

  let audioCtx = null;
  let alarmTimer = null;
  let alarmRings = 0;
  let lastAlarmedQueue = "";

  function unlockAudio() {
    try {
      if (!audioCtx) audioCtx = new (window.AudioContext || window.webkitAudioContext)();
      if (audioCtx.state === "suspended") void audioCtx.resume();
    } catch {}
  }

  function playBellOnce() {
    try {
      unlockAudio();
      if (!audioCtx) return;
      const now = audioCtx.currentTime;
      // Pleasant 2-tone cafe service bell (ding-dong)
      const notes = [[880, 0], [1174.66, 0.22]];
      for (const [freq, offset] of notes) {
        const osc = audioCtx.createOscillator();
        const gain = audioCtx.createGain();
        osc.type = "sine";
        osc.frequency.setValueAtTime(freq, now + offset);
        gain.gain.setValueAtTime(0.22, now + offset);
        gain.gain.exponentialRampToValueAtTime(0.001, now + offset + 0.55);
        osc.connect(gain).connect(audioCtx.destination);
        osc.start(now + offset);
        osc.stop(now + offset + 0.58);
      }
      if (navigator.vibrate) navigator.vibrate([220, 120, 220]);
    } catch {}
  }

  function stopReadyAlarm() {
    if (alarmTimer) {
      clearInterval(alarmTimer);
      alarmTimer = null;
    }
    alarmRings = 0;
    $("stop-alarm-btn")?.classList.add("hidden");
  }

  function startReadyAlarm(queueNo) {
    if (queueNo && lastAlarmedQueue === queueNo) return;
    lastAlarmedQueue = queueNo || "ready";
    stopReadyAlarm();
    $("stop-alarm-btn")?.classList.remove("hidden");
    playBellOnce();
    alarmRings = 1;
    alarmTimer = setInterval(() => {
      if (alarmRings >= 8) {
        stopReadyAlarm();
        return;
      }
      playBellOnce();
      alarmRings++;
    }, 1800);
  }

  document.addEventListener("pointerdown", unlockAudio, { once: true });
  $("stop-alarm-btn")?.addEventListener("click", stopReadyAlarm);

  function applyConfig(cfg) {
    if (!cfg || typeof cfg !== "object") return;
    if (cfg.shop_name) $("shop-name").textContent = cfg.shop_name;
    if (cfg.shop_notice) $("shop-notice").textContent = cfg.shop_notice;
    const sameRun = !myRunId || !cfg.run_id || cfg.run_id === myRunId;
    $("now-serving-no").textContent = (sameRun && cfg.now_serving && cfg.now_serving !== "—") ? cfg.now_serving : "—";
    if (typeof cfg.shop_paused === "boolean") shopPaused = cfg.shop_paused;
    if (typeof cfg.next_queue === "number" && cfg.next_queue >= 1) nextQueueNum = cfg.next_queue;
    pendingCount = (sameRun && typeof cfg.pending_count === "number") ? cfg.pending_count : 0;
    $("shop-paused-banner").classList.toggle("hidden", !shopPaused);
    $("queue-wait-info").textContent = pendingCount > 0
      ? t(`Queue ahead: ${pendingCount} order(s)`, `มีคิวรออยู่ ${pendingCount} คิว`)
      : t("No queue — ready to order!", "ไม่มีคิวรอ สั่งได้เลย!");
    if (Array.isArray(cfg.menu) && cfg.menu.length > 0) {
      menu = cfg.menu.map((m) => ({ ...m }));
    } else if (cfg.sold_out && typeof cfg.sold_out === "object") {
      menu = menu.map((m) => ({ ...m, sold_out: !!cfg.sold_out[m.id] }));
    }
    renderMenu();
    renderCart();
  }

  function applyLang() {
    document.querySelectorAll("[data-th]").forEach((el) => {
      if (!el.dataset.en) el.dataset.en = el.textContent;
      el.textContent = lang === "th" ? el.dataset.th : el.dataset.en;
    });
    renderMenu();
    renderCart();
    renderTicket();
  }

  function renderMenu() {
    $("menu-grid").innerHTML = menu.map((item) => {
      const out = !!item.sold_out;
      const qty = cart[item.id] || 0;
      return `
        <article class="menu-item ${out ? "sold-out" : ""}">
          <div>
            <div class="menu-top">
              <div class="menu-name">${esc(t(item.name || item.name_th, item.name_th || item.name))}</div>
              <span class="menu-emoji">${esc(item.emoji || "☕")}</span>
            </div>
            <div class="menu-desc">${esc(t(item.desc || item.desc_th || "", item.desc_th || item.desc || ""))}</div>
          </div>
          <div class="menu-foot">
            <span class="menu-price">฿${Number(item.price || 0)}</span>
            ${out
              ? `<span class="pill" style="color:#dc2626;background:#fef2f2;border-color:#fecaca;">${t("Sold Out", "หมดชั่วคราว")}</span>`
              : `<div class="qty-box">
                  <button class="qty-btn" type="button" data-act="dec" data-id="${esc(item.id)}" ${qty <= 0 ? "disabled" : ""}>−</button>
                  <span class="qty-val">${qty}</span>
                  <button class="qty-btn" type="button" data-act="inc" data-id="${esc(item.id)}">+</button>
                </div>`}
          </div>
        </article>`;
    }).join("");
  }

  function cartStats() {
    let count = 0;
    let total = 0;
    const parts = [];
    for (const item of menu) {
      const q = cart[item.id] || 0;
      if (q > 0 && !item.sold_out) {
        count += q;
        total += q * Number(item.price || 0);
        parts.push(`${t(item.name || item.name_th, item.name_th || item.name)} x${q}`);
      }
    }
    return { count, total, summary: parts.join(", ") };
  }

  function renderCart() {
    const { count, total } = cartStats();
    $("cart-bar").classList.toggle("hidden", count === 0 || shopPaused);
    $("cart-count").textContent = t(`${count} item(s)`, `${count} รายการ`);
    $("cart-total").textContent = `฿${total}`;
  }

  function renderTicket() {
    const box = $("my-ticket");
    if (!myTicket) {
      box.classList.add("hidden");
      return;
    }
    box.classList.remove("hidden");
    const st = myTicket.status || "waiting";
    box.classList.toggle("ready", st === "ready");
    $("ticket-no").textContent = myTicket.queue_no;
    $("ticket-summary").textContent = `${myTicket.items_summary} · ฿${myTicket.total_baht}`;
    const labels = {
      waiting: t("Waiting in Queue", "รอคิว"),
      preparing: t("Preparing Your Order 🔥", "กำลังชง/เตรียมอาหาร 🔥"),
      ready: t("Ready for Pickup! 🎉", "พร้อมเสิร์ฟแล้ว! เชิญรับที่เคาน์เตอร์ 🎉"),
      done: t("Completed ✓", "รับสินค้าแล้ว ✓"),
      cancelled: t("Order Cancelled ✕", "ออเดอร์ถูกยกเลิก ✕"),
    };
    $("ticket-badge").textContent = labels[st] || st;
    if (st === "cancelled") {
      $("st-waiting").className = "step";
      $("st-preparing").className = "step";
      $("st-ready").className = "step";
      return;
    }
    $("st-waiting").className = "step " + (st === "waiting" ? "active" : "done");
    $("st-preparing").className = "step " + (st === "preparing" ? "active" : (st === "ready" || st === "done" ? "done" : ""));
    $("st-ready").className = "step " + (st === "ready" || st === "done" ? "done" : "");
  }

  async function loadConfig() {
    try {
      const page = await window.HostNow.store.get("store_config", { limit: 50 });
      const latest = page.records?.[page.records.length - 1]?.data;
      if (latest) applyConfig(latest);
    } catch {}
  }

  async function loadMyTicket() {
    try {
      const page = await window.HostNow.store.get("my_orders", { limit: 20 });
      const latest = page.records?.[page.records.length - 1]?.data;
      if (latest) {
        const wasReady = myTicket?.status === "ready";
        myTicket = latest;
        renderTicket();
        if (!wasReady && latest.status === "ready") startReadyAlarm(latest.queue_no);
        if (latest.status === "done") stopReadyAlarm();
      }
    } catch {}
  }

  $("menu-grid").addEventListener("click", (e) => {
    const btn = e.target.closest("[data-act]");
    if (!btn) return;
    const id = btn.dataset.id;
    const cur = cart[id] || 0;
    cart[id] = btn.dataset.act === "inc" ? cur + 1 : Math.max(0, cur - 1);
    renderMenu();
    renderCart();
  });

  $("cart-clear").addEventListener("click", () => {
    cart = {};
    renderMenu();
    renderCart();
  });
  $("quick-notes").addEventListener("click", (e) => {
    const chip = e.target.closest("[data-note]");
    if (!chip) return;
    const inp = $("cust-note");
    const tag = chip.dataset.note;
    inp.value = inp.value.trim() ? `${inp.value.trim()}, ${tag}` : tag;
  });
  $("checkout-open").addEventListener("click", () => {
    const { summary, total } = cartStats();
    $("checkout-summary").textContent = `${summary} — ฿${total}`;
    $("checkout-status").textContent = "";
    $("checkout-modal").showModal();
  });
  $("checkout-close").addEventListener("click", () => $("checkout-modal").close());

  $("checkout-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const { summary, total } = cartStats();
    if (!summary || total <= 0) return;
    const customerName = $("cust-name").value.trim();
    const tableNo = $("cust-table").value.trim() || "Takeaway";
    const note = $("cust-note").value.trim();
    const queueNo = "#A" + String(nextQueueNum).padStart(3, "0");
    nextQueueNum++;
    $("checkout-submit").disabled = true;
    $("checkout-status").textContent = t("Sending order…", "กำลังส่งออเดอร์…");
    try {
      const order = {
        queue_no: queueNo,
        customer_name: customerName,
        table_no: tableNo,
        items_summary: summary,
        total_baht: Math.round(total),
        note,
      };
      await window.HostNow.store.set("orders", order);
      const ticket = { ...order, status: "waiting" };
      await window.HostNow.store.set("my_orders", ticket);
      myTicket = ticket;
      cart = {};
      $("checkout-modal").close();
      renderMenu();
      renderCart();
      renderTicket();
      window.HostNow.rt.emit("order_placed", order);
    } catch (err) {
      $("checkout-status").textContent = err.message;
    } finally {
      $("checkout-submit").disabled = false;
    }
  });

  $("call-staff-btn").addEventListener("click", () => {
    const name = $("cust-name").value.trim() || myTicket?.customer_name || mySessionId || "Guest";
    const table = $("cust-table").value.trim() || myTicket?.table_no || "Counter";
    window.HostNow.rt.emit("call_staff", { name, table, time: new Date().toLocaleTimeString() });
    const b = $("staff-reply-banner");
    b.textContent = t("Staff notified! Please wait a moment.", "แจ้งพนักงานเรียบร้อยแล้ว กรุณารอสักครู่ครับ");
    b.classList.remove("hidden");
  });

  $("lang-btn").addEventListener("click", () => {
    lang = lang === "th" ? "en" : "th";
    applyLang();
  });

  window.HostNow.rt.onStatus((info) => {
    const st = typeof info === "string" ? info : info?.state;
    $("ws-status").textContent = st === "connected" ? t("Live ✓", "เชื่อมต่อสด ✓") : t("Connecting…", "กำลังเชื่อมต่อ…");
  });
  window.HostNow.rt.onPresence((count) => {
    const n = typeof count === "number" ? count : (count?.online ?? 1);
    $("online-count").textContent = String(n);
  });
  window.HostNow.rt.on("queue_called", (p) => {
    if (p?.queue_no) $("now-serving-no").textContent = p.queue_no;
  });
  window.HostNow.rt.on("menu_updated", (p) => applyConfig(p));
  window.HostNow.rt.on("order_status", (p) => {
    if (!myTicket || (p?.queue_no && p.queue_no === myTicket.queue_no)) {
      myTicket = { ...(myTicket || {}), ...p };
      renderTicket();
      if (p?.status === "ready") startReadyAlarm(myTicket.queue_no);
      else if (p?.status === "done" || p?.status === "cancelled") stopReadyAlarm();
    }
  });
  window.HostNow.rt.on("staff_reply", (p) => {
    const b = $("staff-reply-banner");
    b.textContent = `${t("Staff:", "พนักงาน:")} ${p?.message || ""}`;
    b.classList.remove("hidden");
    playBellOnce();
  });

  fetch("/_hostnow/api/session").then((r) => r.json()).then((s) => {
    mySessionId = s.session_id || "";
    myRunId = s.run_id || "";
    void loadConfig();
  }).catch(() => {});
  applyLang();
  window.HostNow.rt.connect();
  void loadConfig();
  void loadMyTicket();
  setInterval(() => { void loadConfig(); void loadMyTicket(); }, 4000);
})();
