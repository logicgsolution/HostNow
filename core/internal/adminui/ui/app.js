const TOKEN = window.__HOSTNOW_TOKEN__;
const ANDROID_HOST = window.__HOSTNOW_APP_MODE__ === "android";

if (ANDROID_HOST) {
  for (const preview of document.querySelectorAll("iframe")) {
    preview.setAttribute("sandbox", "allow-forms allow-scripts allow-same-origin");
  }
}

const state = {
  sites: [],
  selectedSiteId: null,
  mode: "lan",
  lanIPs: [],
  connected: false,
  hostStatus: "offline",
  active: null,
  sessions: [],
  logs: [],
  pendingPreviewId: null,
  importing: false,
  starting: false,
  stopping: false,
  projector: false,
};

const $ = (id) => document.getElementById(id);
let savingLanguage = false;

function siteDisplayName(site) {
  const name = site.name ?? site.site_name;
  if ((site.site_id ?? site.id) === "event-survey" && ["Event Feedback Survey", "แบบสอบถามความพึงพอใจ"].includes(name)) {
    return t("Event Feedback Survey", "แบบสอบถามความพึงพอใจ");
  }
  return name;
}

function adminFetch(path, { json, ...opts } = {}) {
  const headers = { ...opts.headers, "X-HostNow-System-Token": TOKEN };
  if (json !== undefined) {
    headers["Content-Type"] = "application/json";
    opts.body = JSON.stringify(json);
  }
  return fetch(path, { ...opts, headers });
}

async function api(path, opts) {
  const res = await adminFetch(path, opts);
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    if (data.code === "tunnel_dns") {
      throw new Error(t(data.error, "DNS ยังค้นหาชื่อโดเมน Cloudflare ไม่สำเร็จ กรุณาตรวจอินเทอร์เน็ตแล้วเปิด Tunnel อีกครั้ง"));
    }
    throw new Error(data.error || `HTTP ${res.status}`);
  }
  return data;
}

let toastTimer;
function showToast(msg) {
  const el = $("toast");
  el.textContent = msg;
  el.classList.remove("hidden");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => el.classList.add("hidden"), 2600);
}

let stateRequest;
async function fetchState(refresh = false) {
  if (stateRequest) {
    if (!refresh) return;
    stateRequest.abort();
  }
  const request = new AbortController();
  stateRequest = request;
  const timeout = setTimeout(() => request.abort(), 5000);
  try {
    const data = await api("/api/admin/state", { signal: request.signal });
    if (stateRequest !== request) return;
    state.connected = true;
    state.sites = data.sites || [];
    const previous = state.active;
    const wasDown = state.hostStatus === "tunnel-down";
    state.active = data.active || null;
    state.hostStatus = data.host_status;
    if (state.active?.mode === "tunnel" && state.active.run_id === previous?.run_id &&
        state.hostStatus === "online" && (wasDown || previous.base_url !== state.active.base_url)) {
      showToast(t("Cloudflare reconnected. Share the updated QR code.", "เชื่อม Cloudflare แล้ว กรุณาแชร์ QR ใหม่"));
    }
    state.sessions = data.sessions || [];
    state.lanIPs = data.lan_ips || [];
    state.logs = data.logs || [];

    if (!state.sites.some((site) => site.site_id === state.selectedSiteId)) {
      const ready = state.sites.find((s) => s.status === "ready");
      state.selectedSiteId = ready?.site_id ?? null;
    }
  } catch {
    if (stateRequest !== request) return;
    state.connected = false;
    state.active = null;
  } finally {
    clearTimeout(timeout);
    if (stateRequest === request) {
      stateRequest = null;
      render();
    }
  }
}

function render() {
  renderTopBar();
  renderLANSelector();
  $("ui-language").disabled = !state.connected || savingLanguage;
  $("import-btn").disabled = !state.connected || state.importing || !!state.pendingPreviewId;

  if (state.active) {
    $("view-sites").classList.add("hidden");
    $("view-live").classList.remove("hidden");
    renderLiveView();
  } else {
    clearQR();
    $("view-live").classList.add("hidden");
    $("view-sites").classList.remove("hidden");
    $("webview-modal").classList.add("hidden");
    closeGameMaster();
    if ($("gm-consent").open) $("gm-consent").close();
    $("sessions-sheet").classList.add("hidden");
    $("details-sheet").classList.add("hidden");
    $("site-webview-iframe").removeAttribute("src");
    $("projector-iframe").removeAttribute("src");
    delete $("projector-iframe").dataset.loadedRun;
    state.projector = false;
    $("app").classList.remove("projector-active");
    renderPowerGuard();
    renderSitesView();
  }
  document.dispatchEvent(new Event("hostnow:statechange"));
}

function hostLabel() {
  if (!state.connected) return t("DISCONNECTED", "ขาดการเชื่อมต่อ");
  if (state.stopping || state.hostStatus === "stopping") return t("STOPPING", "กำลังหยุด");
  if (state.hostStatus === "starting" || (state.starting && !state.active)) return t("STARTING", "กำลังเปิด");
  if (state.hostStatus === "tunnel-down") return t("TUNNEL DOWN", "Tunnel หลุด");
  if (state.active?.frozen) return t("FROZEN", "พักรับข้อมูล");
  if (state.active?.local_only) return t("THIS DEVICE ONLY", "เครื่องนี้เท่านั้น");
  return state.active ? t("ONLINE", "ออนไลน์") : t("OFFLINE", "ออฟไลน์");
}

function canShare() {
  return state.connected && state.active && state.hostStatus === "online" && !state.stopping;
}

function confirmAction({ title, message, confirmLabel, danger = true }) {
  return new Promise((resolve) => {
    const dlg = $("confirm-dialog");
    $("confirm-title").textContent = title;
    $("confirm-message").textContent = message;
    const okBtn = $("confirm-ok");
    okBtn.textContent = confirmLabel;
    okBtn.className = danger ? "btn btn-danger" : "btn btn-primary";
    const cancelBtn = $("confirm-cancel");

    const done = (val) => {
      okBtn.removeEventListener("click", onOK);
      cancelBtn.removeEventListener("click", onCancel);
      dlg.removeEventListener("cancel", onCancel);
      if (dlg.open) dlg.close();
      resolve(val);
    };
    const onOK = () => done(true);
    const onCancel = () => done(false);
    okBtn.addEventListener("click", onOK);
    cancelBtn.addEventListener("click", onCancel);
    dlg.addEventListener("cancel", onCancel);
    dlg.showModal();
  });
}

function renderTopBar() {
  const badge = $("global-badge");
  badge.textContent = hostLabel();
  badge.className = `status-pill ${canShare() ? (state.active.frozen ? "frozen" : "online") : "offline"}`;
  $("projector-btn").classList.toggle("hidden", !state.active);
  $("subapp-guide-open").classList.toggle("hidden", !!state.active);
  $("support-open")?.classList.toggle("hidden", !!state.active);
  $("topbar-sub").textContent = state.active ? siteDisplayName(state.active) : (state.connected
    ? t("Choose a SubApp to host", "เลือก SubApp เพื่อเริ่มเปิดโฮสต์")
    : t("Connecting to HostNow", "กำลังเชื่อมต่อกับ HostNow"));
}

function renderLANSelector() {
  const row = $("lan-ip-row");
  const sel = $("lan-ip-select");
  row.classList.toggle("hidden", state.mode !== "lan" || state.lanIPs.length < 2);
  const currentIPs = Array.from(sel.options).slice(1).map((opt) => opt.value);
  if (state.lanIPs.join(",") !== currentIPs.join(",")) {
    const previous = sel.value;
    sel.replaceChildren(new Option(t("Automatic", "อัตโนมัติ"), ""),
      ...state.lanIPs.map((ip) => new Option(ip, ip)));
    if (state.lanIPs.includes(previous)) sel.value = previous;
  }
  if (sel.options.length) sel.options[0].textContent = t("Automatic", "อัตโนมัติ");
}

function renderSitesView() {
  $("site-count").textContent = String(state.sites.length);
  $("hostnow-btn-label").textContent = state.starting
    ? (state.mode === "tunnel" ? t("Opening tunnel…", "กำลังเปิด Tunnel…") : t("Starting host…", "กำลังเปิดโฮสต์…"))
    : "HostNow";
  const listEl = $("sites-list");
  const emptyEl = $("sites-empty");
  const selectedObj = state.sites.find((s) => s.site_id === state.selectedSiteId);
  const canManageData = !!selectedObj?.has_store && (selectedObj.status === "ready" || selectedObj.status === "needs_recovery");
  $("site-data-btn").classList.toggle("hidden", !canManageData);
  $("site-data-btn").disabled = !state.connected;
  $("site-config-btn").classList.toggle("hidden", selectedObj?.status !== "ready");
  $("site-config-btn").disabled = !state.connected || state.importing || !!state.pendingPreviewId;

  if (state.sites.length === 0) {
    listEl.innerHTML = "";
    emptyEl.classList.remove("hidden");
    $("hostnow-btn").disabled = true;
    return;
  }

  emptyEl.classList.add("hidden");
  listEl.innerHTML = state.sites.map((site) => {
    const isSel = site.site_id === state.selectedSiteId;
    const isRec = site.status === "needs_recovery";
    return `
      <div class="site-card ${isSel ? "selected" : ""}" data-site-id="${escapeHTML(site.site_id)}">
        <div class="site-card-left">
          <div class="site-radio"></div>
          <div>
            <div class="site-name">${escapeHTML(siteDisplayName(site))}</div>
            <div class="site-meta">
              <span class="tag">${escapeHTML(site.type)}</span>
              <span class="tag">v${escapeHTML(site.version)}</span>
              ${isRec ? `<span class="tag recovery">${t("Needs recovery", "รอกู้คืน")}</span>` : `<span class="tag">${t(`Max ${site.max_sessions} guests`, `สูงสุด ${site.max_sessions} คน`)}</span>`}
            </div>
          </div>
        </div>
        <button class="site-del-btn" type="button" data-delete-id="${escapeHTML(site.site_id)}" title="${t("Delete SubApp", "ลบ SubApp")}" aria-label="${t("Delete SubApp", "ลบ SubApp")}">
          <svg class="ic" viewBox="0 0 24 24" aria-hidden="true"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/><path d="M10 11v6M14 11v6"/><path d="M9 6V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2"/></svg>
        </button>
      </div>
    `;
  }).join("");

  listEl.querySelectorAll(".site-card").forEach((card) => {
    card.addEventListener("click", (e) => {
      if (e.target.closest(".site-del-btn")) return;
      state.selectedSiteId = card.dataset.siteId;
      renderSitesView();
    });
  });

  listEl.querySelectorAll(".site-del-btn").forEach((btn) => {
    btn.disabled = !state.connected;
    btn.addEventListener("click", async (e) => {
      e.stopPropagation();
      const id = btn.dataset.deleteId;
      const targetSite = state.sites.find((s) => s.site_id === id);
      const dbWarn = targetSite?.store_bytes > 0
        ? t(` This will also permanently delete stored data (${(targetSite.store_bytes / 1024).toFixed(1)} KB).`,
          ` การลบนี้จะลบฐานข้อมูล store.db (${(targetSite.store_bytes / 1024).toFixed(1)} KB) ถาวรด้วย`)
        : "";
      const ok = await confirmAction({
        title: t(`Delete "${targetSite ? siteDisplayName(targetSite) : id}"?`, `ลบ "${targetSite ? siteDisplayName(targetSite) : id}" หรือไม่?`),
        message: t(`Remove this SubApp from HostNow.`, `ลบ SubApp นี้ออกจากเครื่องโฮสต์`) + dbWarn,
        confirmLabel: t("Delete", "ลบ SubApp"),
        danger: true,
      });
      if (!ok) return;
      try {
        await api(`/api/admin/sites/${encodeURIComponent(id)}`, { method: "DELETE" });
        if (state.selectedSiteId === id) state.selectedSiteId = null;
        showToast(t(`Deleted ${id}.`, `ลบ ${id} แล้ว`));
        await fetchState(true);
      } catch (err) {
        showToast(t(`Could not delete the SubApp. ${err.message}`, `ลบไม่สำเร็จ: ${err.message}`));
      }
    });
  });

  $("hostnow-btn").disabled = !state.connected || state.starting ||
    state.hostStatus !== "offline" || !selectedObj || selectedObj.status !== "ready";
}

let qrRequest, qrKey, qrObjectURL;
function clearQR() {
  qrRequest?.abort();
  qrRequest = null;
  qrKey = null;
  if (qrObjectURL) {
    URL.revokeObjectURL(qrObjectURL);
    qrObjectURL = null;
  }
  for (const image of [$("live-qr-img"), ...document.querySelectorAll("[data-split-qr]")]) {
    image.classList.add("hidden");
    image.removeAttribute("src");
  }
}

async function refreshQR(active) {
  const key = `${active.run_id}:${active.qr_revision}`;
  if (key === qrKey) return;
  clearQR();
  qrKey = key;
  const request = new AbortController();
  qrRequest = request;
  const timeout = setTimeout(() => request.abort(), 5000);
  const query = new URLSearchParams({ run_id: active.run_id, revision: active.qr_revision });
  try {
    const response = await adminFetch(`/api/admin/qr.png?${query}`, { signal: request.signal });
    if (!response.ok) throw new Error("QR unavailable");
    const png = await response.blob();
    if (qrRequest !== request) return;
    qrObjectURL = URL.createObjectURL(png);
    for (const image of [$("live-qr-img"), ...document.querySelectorAll("[data-split-qr]")]) {
      image.src = qrObjectURL;
      image.classList.remove("hidden");
    }
  } catch {
    if (qrRequest === request) {
      clearQR();
      $("qr-hint").textContent = t("Retrying the QR code…", "กำลังโหลด QR อีกครั้ง");
    }
  } finally {
    clearTimeout(timeout);
    if (qrRequest === request) qrRequest = null;
  }
}

function renderLiveView() {
  const a = state.active;
  const shareable = canShare();
  $("live-site-name").textContent = siteDisplayName(a);
  $("live-mode-label").textContent = a.mode === "tunnel" ? "Cloudflare Tunnel" : "LAN Direct";
  $("live-run-id").textContent = a.run_id;
  $("live-guests").textContent = String(a.active_guests);
  $("mini-guests").textContent = String(a.active_guests);
  $("live-presence").classList.toggle("hidden", a.online_guests == null);
  $("live-online-guests").textContent = String(a.online_guests ?? 0);
  $("live-max-sessions").textContent = String(a.max_sessions);
  $("live-join-url").value = shareable ? a.join_url : "";
  for (const el of document.querySelectorAll("[data-split-site]")) el.textContent = siteDisplayName(a);
  for (const el of document.querySelectorAll("[data-split-guests]")) el.textContent = String(a.active_guests);
  for (const el of document.querySelectorAll("[data-split-max]")) el.textContent = String(a.max_sessions);
  for (const el of document.querySelectorAll("[data-split-url]")) el.textContent = shareable ? a.join_url : "-";
  for (const el of document.querySelectorAll("[data-split-copy]")) el.disabled = !shareable;

  const dot = $("live-state-dot");
  dot.classList.toggle("hidden", !shareable);
  dot.classList.toggle("frozen", !!a.frozen);

  const freezeBtn = $("freeze-btn");
  freezeBtn.classList.toggle("active", !!a.frozen);
  $("freeze-label").textContent = a.frozen ? t("Unfreeze", "เปิดรับข้อมูล") : t("Freeze", "พักรับข้อมูล");

  for (const id of ["rotate-btn", "copy-btn", "copy-link-inline", "share-link-inline"]) {
    $(id).disabled = !shareable;
  }
  const stopping = state.stopping || state.hostStatus === "stopping";
  $("stop-btn").disabled = stopping;
  $("open-site-btn").disabled = stopping;
  $("open-gm-btn").classList.toggle("hidden", !a.game_master);
  $("secondary-actions").classList.toggle("has-admin", !!a.game_master);
  $("open-gm-btn").disabled = stopping;
  if ($("gm-frame").dataset.run && $("gm-frame").dataset.run !== a.run_id) closeGameMaster();
  freezeBtn.disabled = stopping;
  if (shareable) {
    $("qr-hint").textContent = a.local_only
      ? t("This link works on this device only.", "เปิดได้จากเครื่องนี้เท่านั้น")
      : a.mode === "lan"
        ? t("Ask guests to join the same Wi-Fi and scan this QR code (tap QR to expand).", "ให้ผู้เข้าร่วมใช้ Wi-Fi เดียวกัน แล้วสแกน QR (แตะที่รูปเพื่อขยายเต็มจอ)")
        : t("Ask guests to scan this QR code (tap QR to expand).", "ให้ผู้เข้าร่วมสแกน QR ด้วยกล้องมือถือหรือ LINE (แตะที่รูปเพื่อขยายเต็มจอ)");
    if (a.tunnel_dns_fallback) {
      $("qr-hint").textContent = t("The QR code is ready. If you cannot open the link here, select Open as Guest to preview it.",
        "แชร์ QR ได้แล้ว หากเครื่องนี้เปิดลิงก์ไม่ได้ ให้กดเปิดแบบคนทั่วไปเพื่อดูตัวอย่าง");
    }
    void refreshQR(a);
  } else {
    clearQR();
    $("qr-fullscreen").classList.add("hidden");
    $("qr-hint").textContent = stopping ? t("Stopping the host…", "กำลังปิดโฮสต์") :
      t("Reconnecting the tunnel. Open as Guest still works on this device.", "กำลังเชื่อม Tunnel ใหม่ เปิดแบบคนทั่วไปจากเครื่องนี้ได้");
  }

  const webview = $("site-webview-iframe");
  if (webview.dataset.loadedRun && webview.dataset.loadedRun !== a.run_id) {
    $("webview-modal").classList.add("hidden");
    webview.removeAttribute("src");
    delete webview.dataset.loadedRun;
  }

  // Details sheet live fields
  $("det-status").textContent = hostLabel();
  $("det-guests").textContent = `${a.active_guests} / ${a.max_sessions} ${t("guests", "คน")}`;
  $("det-local").textContent = a.local_url;
  const site = state.sites.find((entry) => entry.site_id === a.site_id);
  $("live-data-btn").classList.toggle("hidden", !site?.has_store);
  $("det-store").textContent = site?.has_store
    ? `${(site.store_bytes / (1024 * 1024)).toFixed(2)} / ${site.store_limit_mb} MiB`
    : t("Read-only site", "เว็บแบบอ่านอย่างเดียว");
  $("det-logs").innerHTML = (state.logs || []).slice().reverse()
    .map((l) => `<li><span>${escapeHTML(l.time)}</span>${escapeHTML(t(l.message, l.message_th || l.message))}</li>`)
    .join("") || `<li>${t("No events yet.", "ยังไม่มีเหตุการณ์")}</li>`;

  renderSessionsSheet();
  renderPowerGuard();

  // Projector Mode
  $("app").classList.toggle("projector-active", state.projector);
  $("projector-preview").classList.toggle("hidden", !state.projector);
  if (state.projector && $("projector-iframe").dataset.loadedRun !== a.run_id) {
    $("projector-iframe").src = a.local_join_url;
    $("projector-iframe").dataset.loadedRun = a.run_id;
    $("projector-external").href = a.local_join_url;
  }
}

async function copyJoinLink() {
  if (!canShare()) return;
  const url = state.active.join_url;
  try {
    await navigator.clipboard.writeText(url);
  } catch {
    const inp = $("live-join-url");
    inp.select();
    try {
      if (!document.execCommand("copy")) throw new Error("Copy failed");
    } catch {
      showToast(t("The link is selected. Use your browser's Copy command.", "เลือกลิงก์ไว้แล้ว ใช้เมนูคัดลอกของเบราว์เซอร์"));
      return;
    }
  }
  showToast(t("Join link copied.", "คัดลอกลิงก์เข้าร่วมแล้ว"));
}

function escapeHTML(str) {
  return String(str || "").replace(/[&<>"']/g, (c) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
  }[c]));
}

// Event Wiring
document.querySelectorAll(".seg-btn").forEach((btn) => {
  btn.addEventListener("click", () => {
    document.querySelectorAll(".seg-btn").forEach((b) => b.classList.remove("active"));
    btn.classList.add("active");
    state.mode = btn.dataset.mode;
    renderLANSelector();
  });
});

$("refresh-sites-btn").addEventListener("click", () => fetchState(true));

$("ui-language").addEventListener("change", async (event) => {
  savingLanguage = true;
  event.target.disabled = true;
  try {
    const preference = await api("/api/admin/language", { method: "PUT", json: { language: event.target.value } });
    applyUILanguage(preference.language);
    if (ANDROID_HOST) window.location.assign(`/_android/language?lang=${uiLanguage}`);
  } catch {
    event.target.value = uiLanguage;
    showToast(t("Could not save the language. Try again.", "บันทึกภาษาไม่สำเร็จ กรุณาลองอีกครั้ง"));
  } finally {
    savingLanguage = false;
    render();
  }
});

$("hostnow-btn").addEventListener("click", async () => {
  if (!state.connected || !state.selectedSiteId || state.starting) return;
  state.starting = true;
  render();
  try {
    const run = await api("/api/admin/start", {
      method: "POST",
      json: {
        site_id: state.selectedSiteId,
        mode: state.mode,
        lan_ip: state.mode === "lan" ? $("lan-ip-select").value : "",
      },
    });
    showToast(run.local_only ? t("The host is running. The link works on this device only.", "เปิดโฮสต์แล้ว ลิงก์ใช้ได้เฉพาะเครื่องนี้") :
      t("The host is ready to accept guests.", "เปิดโฮสต์สำเร็จ พร้อมสแกน QR"));
  } catch (err) {
    showToast(t(`Could not start the host. ${err.message}`, `เปิดโฮสต์ไม่สำเร็จ: ${err.message}`));
  } finally {
    state.starting = false;
    await fetchState(true);
  }
});

$("rotate-btn").addEventListener("click", async () => {
  if (!canShare()) return;
  try {
    await api("/api/admin/rotate", { method: "POST" });
    showToast(t("New QR code created. Guests already in the room can stay.", "สร้าง QR ใหม่แล้ว ผู้เข้าร่วมเดิมยังอยู่ในห้อง"));
    await fetchState(true);
  } catch (err) {
    showToast(err.message);
  }
});

$("copy-btn").addEventListener("click", copyJoinLink);
$("copy-link-inline").addEventListener("click", copyJoinLink);
for (const btn of document.querySelectorAll("[data-split-copy]")) {
  btn.addEventListener("click", copyJoinLink);
}
for (const btn of document.querySelectorAll("[data-split-qr-btn]")) {
  btn.addEventListener("click", () => {
    if (!qrObjectURL || !state.active) return;
    $("qr-fs-title").textContent = siteDisplayName(state.active);
    $("qr-fs-img").src = qrObjectURL;
    $("qr-fs-meta").textContent = canShare() ? state.active.join_url : "";
    $("qr-fullscreen").classList.remove("hidden");
  });
}
for (const btn of document.querySelectorAll("[data-toggle-rail]")) {
  btn.addEventListener("click", () => {
    btn.closest(".webview-shell")?.querySelector(".webview-body")?.classList.toggle("rail-collapsed");
  });
}

$("share-link-inline").addEventListener("click", async () => {
  if (!canShare()) return;
  if (ANDROID_HOST) {
    window.location.assign(`/_android/share?${new URLSearchParams({ url: state.active.join_url })}`);
    return;
  }
  if (navigator.share) {
    try {
      await navigator.share({ title: state.active.site_name, url: state.active.join_url });
      return;
    } catch {}
  }
  await copyJoinLink();
});

$("freeze-btn").addEventListener("click", async () => {
  if (!state.active) return;
  try {
    const next = !state.active.frozen;
    await api("/api/admin/freeze", { method: "POST", json: { frozen: next } });
    showToast(next ? t("New submissions are paused.", "พักรับข้อมูลใหม่แล้ว") : t("New submissions are open.", "เปิดรับข้อมูลใหม่แล้ว"));
    await fetchState(true);
  } catch (err) {
    showToast(err.message);
  }
});

$("stop-btn").addEventListener("click", async () => {
  if (!state.active || state.stopping) return;
  const activeCount = state.active.active_guests || 0;
  if (activeCount > 0) {
    const ok = await confirmAction({
      title: t("Stop hosting?", "หยุดเปิดโฮสต์หรือไม่?"),
      message: t(`Stopping will disconnect ${activeCount} active guest(s) and close the join link.`,
        `การหยุดโฮสต์จะตัดการเชื่อมต่อผู้เข้าร่วม ${activeCount} คน และปิดลิงก์เข้าร่วมทันที`),
      confirmLabel: t("Stop Host", "หยุดโฮสต์"),
      danger: true,
    });
    if (!ok) return;
  }
  state.stopping = true;
  render();
  try {
    await api("/api/admin/stop", { method: "POST" });
    showToast(t("Host stopped and guest sessions ended.", "ปิดโฮสต์และยกเลิกเซสชันผู้เข้าร่วมแล้ว"));
  } catch (err) {
    showToast(err.message);
  } finally {
    state.stopping = false;
    await fetchState(true);
  }
});

// Fullscreen QR Mode (tap QR frame to expand)
$("qr-expand-btn").addEventListener("click", () => {
  if (!canShare() || !qrObjectURL || !state.active) return;
  $("qr-fs-title").textContent = siteDisplayName(state.active);
  $("qr-fs-img").src = qrObjectURL;
  $("qr-fs-meta").textContent = `${state.active.active_guests} / ${state.active.max_sessions} ${t("guests", "คน")}`;
  $("qr-fullscreen").classList.remove("hidden");
});
$("qr-fs-close").addEventListener("click", () => $("qr-fullscreen").classList.add("hidden"));
$("qr-fullscreen").addEventListener("click", (e) => {
  if (e.target === $("qr-fullscreen")) $("qr-fullscreen").classList.add("hidden");
});

$("projector-btn").addEventListener("click", () => {
  state.projector = !state.projector;
  renderLiveView();
});

function renderSessionsSheet() {
  const list = state.sessions || [];
  $("sessions-sheet-count").textContent = String(list.length);
  const listEl = $("sessions-list");
  const emptyEl = $("sessions-empty");
  if (list.length === 0) {
    listEl.innerHTML = "";
    emptyEl.classList.remove("hidden");
    return;
  }
  emptyEl.classList.add("hidden");
  listEl.innerHTML = list.map((s) => `
    <div class="session-row">
      <div class="session-info">
        <div class="session-id">${escapeHTML(s.session_id)}</div>
        <div class="session-sub">
          <span class="tag">${s.is_local ? t("Local Preview", "ตัวอย่างในเครื่อง") : escapeHTML(s.client_ip || t("Guest", "ผู้เข้าร่วม"))}</span>
          <span>${t("Joined", "เข้าร่วม")} ${escapeHTML(s.joined_at)}</span>
          <span>${t("Last seen", "ใช้งานล่าสุด")} ${escapeHTML(s.last_seen)}</span>
        </div>
      </div>
      <button class="kick-btn" type="button" data-kick-id="${escapeHTML(s.session_id)}">${t("Remove", "ให้ออกจากห้อง")}</button>
    </div>
  `).join("");

  listEl.querySelectorAll(".kick-btn").forEach((btn) => {
    btn.addEventListener("click", async () => {
      const sid = btn.dataset.kickId;
      try {
        await api("/api/admin/sessions/kick", { method: "POST", json: { session_id: sid } });
        showToast(t(`Removed session ${sid}.`, `ยกเลิกเซสชัน ${sid} แล้ว`));
        await fetchState(true);
      } catch (err) {
        showToast(t(`Could not remove the guest. ${err.message}`, `ให้ออกจากห้องไม่สำเร็จ: ${err.message}`));
      }
    });
  });
}

// Sessions Bottom Sheet
$("guest-counter-btn").addEventListener("click", () => {
  renderSessionsSheet();
  $("sessions-sheet").classList.remove("hidden");
});
$("close-sessions-btn").addEventListener("click", () => $("sessions-sheet").classList.add("hidden"));
$("sessions-sheet").addEventListener("click", (e) => {
  if (e.target === $("sessions-sheet")) $("sessions-sheet").classList.add("hidden");
});

// Details Bottom Sheet
$("details-btn").addEventListener("click", () => $("details-sheet").classList.remove("hidden"));
$("close-details-btn").addEventListener("click", () => $("details-sheet").classList.add("hidden"));
$("details-sheet").addEventListener("click", (e) => {
  if (e.target === $("details-sheet")) $("details-sheet").classList.add("hidden");
});

// In-App Live WebView + Floating QR Mini-Bar
$("open-site-btn").addEventListener("click", () => {
  if (!state.active) return;
  $("site-webview-iframe").src = state.active.local_join_url;
  $("site-webview-iframe").dataset.loadedRun = state.active.run_id;
  $("open-new-tab").href = state.active.local_join_url;
  $("webview-modal").classList.remove("hidden");
});
$("close-webview-btn").addEventListener("click", () => $("webview-modal").classList.add("hidden"));
$("mini-qr-btn").addEventListener("click", () => $("webview-modal").classList.add("hidden"));

function closeGameMaster() {
  $("gm-view").classList.add("hidden");
  const frame = $("gm-frame");
  frame.removeAttribute("src");
  delete frame.dataset.run;
}

function renderGameMasterPolicy(policy) {
  const commands = [
    [t("Receive from guests", "รับเหตุการณ์จากผู้เล่น"), policy.guest_events],
    [t("Send to everyone", "ส่งถึงผู้เล่นทั้งห้อง"), policy.broadcast_events],
    [t("Send to one session", "ส่งถึงผู้เล่นรายคน"), policy.session_events],
  ];
  const entries = commands.filter(([, names]) => names?.length)
    .map(([label, names]) => "<li>" + label + " · " + escapeHTML(names.join(", ")) + "</li>");
  for (const [name, rights] of Object.entries(policy.collections ?? {})) {
    const actions = [];
    if (rights.read) actions.push(t("Read", "อ่าน"));
    if (rights.write) actions.push(t("Write", "เขียน"));
    if (actions.length) entries.push("<li>" + escapeHTML(name) + " · " + actions.join(", ") + "</li>");
  }
  return "<section class=\"consent-policy\"><h4>" + t("Game Master Permissions", "สิทธิ์ผู้คุมเกม") +
    "</h4><p>" + t("Control page", "หน้าคุมเกม") + " · <code>" + escapeHTML(policy.entry) +
    "</code></p><ul>" + entries.join("") + "</ul></section>";
}

let gmConsentRun;
$("open-gm-btn").addEventListener("click", () => {
  const active = state.active;
  if (!active?.game_master) return;
  gmConsentRun = active.run_id;
  $("gm-consent-body").innerHTML = renderGameMasterPolicy(active.game_master);
  $("gm-consent").showModal();
});
$("gm-cancel").addEventListener("click", () => $("gm-consent").close());
$("close-gm-btn").addEventListener("click", closeGameMaster);
$("gm-approve").addEventListener("click", async () => {
  const run = gmConsentRun;
  $("gm-approve").disabled = true;
  try {
    const result = await api("/api/admin/gm/open", { method: "POST", json: { run_id: run, approve: true } });
    if (state.active?.run_id !== run || !$("gm-consent").open) return;
    const url = new URL(result.url);
    url.searchParams.set("lang", uiLanguage);
    const frame = $("gm-frame");
    frame.dataset.run = run;
    frame.src = url.href;
    $("gm-consent").close();
    $("gm-view").classList.remove("hidden");
  } catch (error) {
    $("gm-consent").close();
    showToast(t("Could not open Game Master. ", "เปิดหน้าคุมเกมไม่สำเร็จ · ") + error.message);
  } finally {
    $("gm-approve").disabled = false;
  }
});

function renderCollectionPolicy(name, policy) {
  const guestRights = {
    host_only: t("Guests can read across runs.", "อ่านได้ทุกรอบ"),
    host_private: t("Guests have no access to this collection.", "ผู้เข้าร่วมไม่มีสิทธิ์เข้าถึงชุดข้อมูลนี้"),
    room_shared: policy.allow_shared_mutation
      ? t("Guests can read, add, edit, and delete shared records in this run.", "อ่าน เพิ่ม แก้ไข และลบข้อมูลร่วมกันในรอบนี้")
      : t("Guests can read and add records in this run, and edit or delete their own records.", "อ่านข้อมูลรอบนี้ เพิ่มรายการ และแก้ไขหรือลบรายการของตนเอง"),
    session_scoped: t("Guests can read, add, edit, and delete only their own records in this run.", "อ่าน เพิ่ม แก้ไข และลบเฉพาะรายการของตนเองในรอบนี้"),
    append_only: t("Guests can submit new records only.", "ส่งรายการใหม่ได้อย่างเดียว"),
  };
  const exportable = policy.exportable ?? (policy.scope === "append_only");
  const perRun = ["room_shared", "session_scoped"].includes(policy.scope) && policy.retention !== "persistent";
  const fields = Object.keys(policy.schema?.properties ?? {});
  const exportLabel = exportable ? t("CSV and JSON export allowed", "ส่งออก CSV/JSON ได้") : t("Export disabled", "ปิดการส่งออก");
  const retention = perRun ? t("Clears previous records when a new run starts", "ล้างข้อมูลรอบก่อนเมื่อเริ่มรอบใหม่") : t("Keeps records across runs", "เก็บข้อมูลข้ามรอบ");
  const maxWrites = escapeHTML(policy.max_writes_per_session);
  return `
    <li class="consent-collection">
      <div><strong>${escapeHTML(name)}</strong> <code>${escapeHTML(policy.scope)}</code></div>
      <p>${t("Guest access", "ผู้เข้าร่วม")} · ${guestRights[policy.scope]}</p>
      ${fields.length ? `<p>${t("Declared fields", "ฟิลด์ที่ประกาศ")} · ${escapeHTML(fields.join(", "))}</p>` : ""}
      <p>${exportLabel} · ${retention}</p>
      ${policy.max_writes_per_session > 0 ? `<p>${t(`Up to ${maxWrites} writes per session per run`, `เขียนได้ ${maxWrites} ครั้งต่อเซสชันต่อรอบ`)}</p>` : ""}
    </li>
  `;
}

function renderConsentPolicies(manifest, gameMaster) {
  const limits = manifest.limits;
  const quotas = [
    [t("Guests", "ผู้เข้าร่วม"), `${limits.max_sessions} ${t("sessions", "เซสชัน")}`],
    [t("Database size", "ไฟล์ฐานข้อมูล"), `${limits.max_db_size_mb} MiB`],
    [t("Payload per request", "ข้อมูลต่อคำขอ"), `${limits.max_payload_kb} KiB`],
    [t("Store API limit per session and IP", "อัตราคำขอ Store API ต่อเซสชันและต่อ IP"), `${limits.rate_limit_per_sec} ${t("requests/s", "ครั้ง/วินาที")}`],
  ];
  if (manifest.realtime?.enabled) {
    quotas.push([t("WebSocket presence", "สถานะออนไลน์ผ่าน WebSocket"), t("Enabled", "เปิดใช้งาน")]);
    quotas.push([t("WebSocket message size", "ขนาดข้อความ WebSocket"), `${manifest.realtime.max_ws_message_kb} KiB`]);
  }
  const items = Object.entries(manifest.collections ?? {});
  return `
    <section class="consent-policy">
      <h4>${t("Effective Limits", "โควต้าที่ใช้จริง")}</h4>
      <dl class="kv-grid">
        ${quotas.map(([label, value]) => `<div class="kv"><dt class="k">${label}</dt><dd>${escapeHTML(value)}</dd></div>`).join("")}
      </dl>
    </section>
    <section class="consent-policy">
      <h4>${t("Collections and Guest Permissions", "ชุดข้อมูลและสิทธิ์ผู้เข้าร่วม")}</h4>
      ${items.length
        ? `<ul class="consent-collections">${items.map(([name, policy]) => renderCollectionPolicy(name, policy)).join("")}</ul>`
        : `<p>${t("This package serves read-only web files.", "แพ็กเกจนี้ประกาศให้ใช้ไฟล์เว็บแบบอ่านอย่างเดียว")}</p>`}
    </section>
    ${gameMaster ? renderGameMasterPolicy(gameMaster) : ""}
  `;
}

function showImportConsent(prev) {
  state.pendingPreviewId = prev.preview_id;
  const m = prev.manifest;
  const modal = $("consent-modal");
  modal.dataset.configOnly = String(!!prev.config_only);
  $("consent-title").textContent = prev.config_only ? t("Review SubApp Settings", "ยืนยันการปรับค่า SubApp") :
    t("Review SubApp Permissions", "ยืนยันสิทธิ์ก่อนติดตั้ง SubApp");
  const hasWidening = (prev.scope_widening_warnings || []).length > 0;
  const warnHTML = hasWidening
    ? `<div class="warn-box"><strong>${t("⚠️ Guest access is expanding", "⚠️ แจ้งเตือนการขยายสิทธิ์ข้อมูล")}</strong><br>` +
      prev.scope_widening_warnings.map((w) => `• ${escapeHTML(w.Collection)} · ${escapeHTML(w.OldScope)} → ${escapeHTML(w.NewScope)}`).join("<br>") +
      `<label class="scope-confirm"><input name="scope-widening-choice" value="clear" type="radio">` +
      `<span>${t("Clear existing records in the listed collections before updating (Recommended for private data).", "ล้างข้อมูลเดิมในชุดข้อมูลข้างต้นก่อนอัปเดต (แนะนำสำหรับข้อมูลส่วนตัว)")}</span></label>` +
      `<label class="scope-confirm"><input id="scope-widening-ack" name="scope-widening-choice" value="keep" type="radio">` +
      `<span>${t("Keep existing records and confirm guests will be able to read them.", "เก็บข้อมูลเดิมไว้และยืนยันว่าผู้เข้าร่วมจะอ่านได้กว้างขึ้น")}</span></label></div>`
    : "";
  const sizeHTML = prev.config_only ? "" :
    `<div class="kv"><span class="k">${t("Files / Size", "จำนวนไฟล์ / ขนาด")}</span><strong>${prev.file_count} ${t("files", "ไฟล์")} (${(prev.total_bytes / 1024).toFixed(1)} KB)</strong></div>`;
  const operation = prev.config_only ? t("Update manifest.json", "ปรับ manifest.json") :
    (prev.is_update ? t("Safe Update (keeps existing data)", "อัปเดตโดยเก็บข้อมูลเดิม") : t("New installation", "ติดตั้งใหม่"));
  const body = $("consent-body");
  body.innerHTML = `
    <div class="kv-grid">
      <div class="kv"><span class="k">${t("SubApp Name", "ชื่อ SubApp")}</span><strong>${escapeHTML(siteDisplayName(m))}</strong></div>
      <div class="kv"><span class="k">${t("Site ID / Version", "Site ID / เวอร์ชัน")}</span><code>${escapeHTML(m.id)} (v${escapeHTML(m.version)})</code></div>
      ${sizeHTML}
      <div class="kv"><span class="k">${t("Change", "การเปลี่ยนแปลง")}</span><strong>${operation}</strong></div>
    </div>
    ${warnHTML}
    ${prev.store_over_new_quota
      ? `<p class="warn-box">${t("The database exceeds the new limit. New writes pause until you free space or raise the limit.", "ฐานข้อมูลเดิมเกินโควต้าใหม่ ระบบจะพักการเขียนใหม่จนกว่าจะคืนพื้นที่หรือเพิ่มโควต้า")}</p>`
      : ""}
    ${Array.isArray(prev.published_files) && prev.published_files.length > 0
      ? `<details class="site-config-current" style="margin-top:0.75rem;"><summary>${t(`Files visible to guests (${prev.published_files.length})`, `ไฟล์ที่จะเปิดให้ผู้เข้าร่วมอ่าน (${prev.published_files.length} ไฟล์)`)}</summary><ul class="log-list" style="margin-top:0.45rem;max-height:130px;">${prev.published_files.map((f) => `<li>${escapeHTML(f)}</li>`).join("")}</ul></details>`
      : ""}
    ${renderConsentPolicies(m, prev.game_master)}
  `;
  const approveBtn = $("consent-approve");
  approveBtn.textContent = prev.config_only ? t("Save Settings", "บันทึกการตั้งค่า") : t("Approve & Install", "อนุมัติและติดตั้ง");
  approveBtn.disabled = hasWidening;
  body.querySelectorAll('input[name="scope-widening-choice"]').forEach((radio) => {
    radio.addEventListener("change", () => {
      const chosen = body.querySelector('input[name="scope-widening-choice"]:checked');
      approveBtn.disabled = state.importing || !chosen;
    });
  });
  modal.classList.remove("hidden");
  body.scrollTop = 0;
}

// Import .zip Flow (6-Step Safe Import -> Consent Sheet)
$("import-btn").addEventListener("click", () => $("zip-input").click());
$("zip-input").addEventListener("change", async (e) => {
  const file = e.target.files[0];
  e.target.value = "";
  if (!file || !state.connected || state.importing || state.pendingPreviewId) return;
  state.importing = true;
  $("import-btn").disabled = true;
  showToast(t("Checking the package…", "กำลังตรวจความปลอดภัยของแพ็กเกจ…"));
  const fd = new FormData();
  fd.append("package", file);
  try {
    const prev = await api("/api/admin/import/stage", { method: "POST", body: fd });
    showImportConsent(prev);
  } catch (err) {
    showToast(t(`Could not check the package. ${err.message}`, `ตรวจแพ็กเกจไม่ผ่าน: ${err.message}`));
  } finally {
    state.importing = false;
    $("import-btn").disabled = !state.connected || !!state.pendingPreviewId;
  }
});

async function cancelConsent() {
  if (state.importing) return;
  $("consent-modal").classList.add("hidden");
  const id = state.pendingPreviewId;
  state.pendingPreviewId = null;
  $("import-btn").disabled = !state.connected;
  $("site-config-btn").disabled = !state.connected;
  if (id) await api("/api/admin/import/abort", { method: "POST", json: { preview_id: id } }).catch(() => {});
}
$("consent-cancel").addEventListener("click", cancelConsent);
$("consent-cancel-top").addEventListener("click", cancelConsent);

$("consent-approve").addEventListener("click", async () => {
  if (!state.connected || !state.pendingPreviewId || state.importing) return;
  const editingConfig = $("consent-modal").dataset.configOnly === "true";
  state.importing = true;
  $("import-btn").disabled = true;
  $("consent-approve").disabled = true;
  $("consent-cancel").disabled = true;
  $("consent-cancel-top").disabled = true;
  try {
    const wideningChoice = $("consent-body").querySelector('input[name="scope-widening-choice"]:checked')?.value || "";
    const res = await api("/api/admin/import/commit", {
      method: "POST",
      json: {
        preview_id: state.pendingPreviewId,
        acknowledge_scope_widening: wideningChoice === "keep" || wideningChoice === "clear",
        clear_widened_collections: wideningChoice === "clear",
      },
    });
    state.selectedSiteId = res.installed;
    showToast(editingConfig ? t("Settings saved.", "บันทึกการตั้งค่าแล้ว") : t(`Installed "${res.installed}".`, `ติดตั้ง "${res.installed}" สำเร็จ`));
    await fetchState(true);
  } catch (err) {
    const failure = editingConfig ? t("Could not save settings.", "บันทึกการตั้งค่าไม่สำเร็จ") : t("Could not install the SubApp.", "ติดตั้ง SubApp ไม่สำเร็จ");
    showToast(`${failure} ${err.message}`);
  } finally {
    state.pendingPreviewId = null;
    state.importing = false;
    $("consent-modal").classList.add("hidden");
    $("consent-cancel").disabled = false;
    $("consent-cancel-top").disabled = false;
    $("import-btn").disabled = !state.connected;
    $("site-config-btn").disabled = !state.connected;
  }
});

const deviceGuard = {
  batteryPct: -1,
  charging: false,
  network: "unknown",
  keepScreenOn: ANDROID_HOST,
  appliedKeepScreen: false,
};

function syncKeepScreenOn(shouldKeep) {
  if (!ANDROID_HOST || deviceGuard.appliedKeepScreen === shouldKeep) return;
  deviceGuard.appliedKeepScreen = shouldKeep;
  window.location.href = `/_android/keep-screen-on?on=${shouldKeep ? "1" : "0"}`;
}

function renderPowerGuard() {
  const strip = $("power-guard-strip");
  const banner = $("power-guard-banner");
  if (!state.active) {
    strip?.classList.add("hidden");
    banner?.classList.add("hidden");
    syncKeepScreenOn(false);
    return;
  }
  const alerts = [];
  if (state.active.store_full) {
    alerts.push(t(
      "Storage is full — host is running in read-only mode. Export or clear old records to record new runs.",
      "พื้นที่เก็บข้อมูลเต็ม — โฮสต์กำลังทำงานในโหมดอ่านอย่างเดียว กรุณาส่งออกหรือล้างข้อมูลเก่าเพื่อบันทึกรอบใหม่",
    ));
  }
  if (!ANDROID_HOST) {
    strip?.classList.add("hidden");
    if (alerts.length > 0) {
      banner.textContent = alerts.join(" ");
      banner.classList.remove("hidden");
    } else {
      banner?.classList.add("hidden");
    }
    return;
  }
  strip.classList.remove("hidden");
  syncKeepScreenOn(deviceGuard.keepScreenOn);
  const keepBtn = $("keep-screen-btn");
  keepBtn.classList.toggle("active", deviceGuard.keepScreenOn);
  keepBtn.textContent = deviceGuard.keepScreenOn
    ? t("Screen On: ON", "เปิดจอค้างไว้: เปิด")
    : t("Screen On: OFF", "เปิดจอค้างไว้: ปิด");

  const battEl = $("device-battery-pill");
  if (deviceGuard.batteryPct >= 0) {
    battEl.textContent = `${deviceGuard.charging ? "⚡ " : ""}${deviceGuard.batteryPct}%`;
    battEl.classList.remove("hidden");
  } else {
    battEl.classList.add("hidden");
  }

  if (deviceGuard.batteryPct >= 0 && deviceGuard.batteryPct < 15 && !deviceGuard.charging) {
    alerts.push(t(
      `Low battery (${deviceGuard.batteryPct}%) — plug in a charger to keep HostNow online.`,
      `แบตเตอรี่ต่ำ (${deviceGuard.batteryPct}%) — กรุณาเสียบสายชาร์จเพื่อไม่ให้โฮสต์ดับ`,
    ));
  }
  if (deviceGuard.network === "none") {
    alerts.push(t(
      "Network disconnected — guests cannot reach this host until connection returns.",
      "เครือข่ายขาดการเชื่อมต่อ — ผู้เข้าร่วมจะเข้าไม่ได้จนกว่าสัญญาณจะกลับมา",
    ));
  } else if (state.active.mode === "lan" && deviceGuard.network === "cellular") {
    alerts.push(t(
      "Switched to cellular (4G/5G) while in LAN mode — reconnect Wi-Fi or switch to Cloudflare Tunnel.",
      "สลับเป็นเน็ตมือถือ (4G/5G) ระหว่างโหมด LAN — กรุณาเชื่อม Wi-Fi หรือสลับไปใช้ Cloudflare Tunnel",
    ));
  }
  if (alerts.length > 0) {
    banner.textContent = alerts.join(" ");
    banner.classList.remove("hidden");
  } else {
    banner.classList.add("hidden");
  }
}

window.hostNowDeviceStatus = (batteryPct, charging, network) => {
  const prevNet = deviceGuard.network;
  deviceGuard.batteryPct = Number(batteryPct);
  deviceGuard.charging = !!charging;
  deviceGuard.network = String(network || "unknown");
  if (prevNet !== "unknown" && prevNet !== deviceGuard.network && state.active) {
    if (deviceGuard.network === "wifi") showToast(t("Connected to Wi-Fi.", "เชื่อมต่อ Wi-Fi แล้ว"));
    else if (deviceGuard.network === "cellular") showToast(t("Switched to mobile data (4G/5G).", "สลับเป็นเน็ตมือถือ (4G/5G) แล้ว"));
  }
  renderPowerGuard();
};

$("keep-screen-btn")?.addEventListener("click", () => {
  deviceGuard.keepScreenOn = !deviceGuard.keepScreenOn;
  renderPowerGuard();
});

$("support-open")?.addEventListener("click", () => $("support-dialog")?.showModal());
$("support-close")?.addEventListener("click", () => $("support-dialog")?.close());
$("support-dialog")?.addEventListener("click", (e) => {
  if (e.target === $("support-dialog")) $("support-dialog").close();
});
if (ANDROID_HOST) {
  $("support-youtube-link")?.addEventListener("click", (e) => {
    e.preventDefault();
    window.location.assign("/_android/open-external?target=youtube");
  });
  $("support-github-link")?.addEventListener("click", (e) => {
    e.preventDefault();
    window.location.assign("/_android/open-external?target=github");
  });
  $("market-submit-link")?.addEventListener("click", (e) => {
    e.preventDefault();
    window.location.assign("/_android/open-external?target=submit");
  });
}

// SubApp Market Dialog (GitHub-hosted Free Community Catalog)
(() => {
  const dlg = $("market-dialog");
  const listEl = $("market-list");
  const statusEl = $("market-status");
  const searchEl = $("market-search");
  const customUrlEl = $("market-custom-url");
  if (!dlg) return;

  let items = [];
  let activeCat = "all";
  let installing = false;

  function renderMarket() {
    const q = (searchEl.value || "").trim().toLowerCase();
    const filtered = items.filter((item) => {
      if (activeCat !== "all" && item.category !== activeCat) return false;
      if (!q) return true;
      return `${item.name} ${item.name_th || ""} ${item.description} ${item.description_th || ""} ${item.author}`
        .toLowerCase().includes(q);
    });
    if (filtered.length === 0) {
      const emptyMsg = items.length === 0
        ? t("No SubApps in Market yet — click Submit SubApp below to share yours!", "ยังไม่มี SubApp ในตลาด — กดปุ่ม ส่ง SubApp เข้า Market ด้านล่างเพื่อแชร์แอปของคุณได้เลย!")
        : t("No matching SubApps found.", "ไม่พบ SubApp ที่ตรงกับคำค้นหา");
      listEl.innerHTML = `<p class="empty-state" style="padding:1.25rem;">${emptyMsg}</p>`;
      return;
    }
    listEl.innerHTML = filtered.map((item) => {
      const existing = state.sites.find((s) => s.site_id === item.id);
      const title = t(item.name, item.name_th || item.name);
      const desc = t(item.description, item.description_th || item.description);
      const btnLabel = existing
        ? (existing.version === item.version ? t("Reinstall", "ติดตั้งซ้ำ") : t(`Update v${item.version}`, `อัปเดต v${item.version}`))
        : t("Install", "ติดตั้งฟรี");
      return `
        <article class="market-card">
          <div class="market-card-head">
            <div>
              <div class="market-card-title">${escapeHTML(title)}</div>
              <div class="site-meta" style="margin-top:0.2rem;">
                <span class="meta-tag">v${escapeHTML(item.version)}</span>
                <span class="meta-tag">${escapeHTML(String(item.size_kb || 1))} KB</span>
                ${item.has_store ? `<span class="meta-tag">SQLite</span>` : ""}
                ${item.has_realtime ? `<span class="meta-tag">Real-Time</span>` : ""}
                ${item.has_admin ? `<span class="meta-tag">App Admin</span>` : ""}
                ${existing ? `<span class="meta-tag" style="color:#34d399;">${t("Installed", "ติดตั้งแล้ว")}</span>` : ""}
              </div>
            </div>
            <button class="btn btn-primary market-install-btn" type="button" style="padding:0.48rem 0.85rem;font-size:0.8rem;"
              data-url="${escapeHTML(item.download_url)}" data-sha="${escapeHTML(item.sha256)}" ${installing ? "disabled" : ""}>
              ${btnLabel}
            </button>
          </div>
          <p class="market-card-desc">${escapeHTML(desc)}</p>
          <div class="market-card-foot">
            <span style="font-size:0.74rem;color:var(--muted);">${t("By", "โดย")} ${escapeHTML(item.author || "Community")}</span>
          </div>
        </article>`;
    }).join("");

    listEl.querySelectorAll(".market-install-btn").forEach((btn) => {
      btn.addEventListener("click", async () => {
        if (installing || state.importing || state.pendingPreviewId) return;
        installing = true;
        renderMarket();
        statusEl.textContent = t("Downloading & verifying SHA-256…", "กำลังดาวน์โหลดและตรวจความถูกต้อง SHA-256…");
        try {
          const prev = await api("/api/admin/market/install", {
            method: "POST",
            json: { download_url: btn.dataset.url, sha256: btn.dataset.sha },
          });
          dlg.close();
          showImportConsent(prev);
        } catch (err) {
          statusEl.textContent = t(`Install failed: ${err.message}`, `ติดตั้งไม่สำเร็จ: ${err.message}`);
        } finally {
          installing = false;
          renderMarket();
        }
      });
    });
  }

  async function loadCatalog(customURL = "") {
    statusEl.textContent = t("Loading SubApp Market…", "กำลังโหลดรายการตลาด SubApp…");
    listEl.innerHTML = "";
    try {
      const qs = customURL ? `?url=${encodeURIComponent(customURL)}` : "";
      const cat = await api(`/api/admin/market/catalog${qs}`);
      items = Array.isArray(cat.items) ? cat.items : [];
      statusEl.textContent = cat.offline
        ? t("Offline mode — showing built-in catalog (connect internet to download).", "โหมดออฟไลน์ — แสดงรายการเริ่มต้น (ต้องต่ออินเทอร์เน็ตเพื่อดาวน์โหลด)")
        : t(`${items.length} free SubApp(s) available · SHA-256 verified`, `พบ ${items.length} SubApp ฟรี · ตรวจสอบความปลอดภัยด้วย SHA-256`);
      renderMarket();
    } catch (err) {
      statusEl.textContent = t(`Could not load market: ${err.message}`, `โหลดตลาดแอปไม่สำเร็จ: ${err.message}`);
    }
  }

  $("market-open-btn")?.addEventListener("click", () => {
    if (!state.connected || state.importing || state.pendingPreviewId) return;
    dlg.showModal();
    void loadCatalog(customUrlEl.value.trim());
  });
  $("market-close")?.addEventListener("click", () => dlg.close());
  $("market-refresh")?.addEventListener("click", () => void loadCatalog(customUrlEl.value.trim()));
  $("market-load-custom")?.addEventListener("click", () => void loadCatalog(customUrlEl.value.trim()));
  searchEl?.addEventListener("input", renderMarket);
  $("market-cats")?.querySelectorAll("[data-cat]").forEach((btn) => {
    btn.addEventListener("click", () => {
      activeCat = btn.dataset.cat;
      $("market-cats").querySelectorAll("[data-cat]").forEach((b) => b.classList.toggle("active", b === btn));
      renderMarket();
    });
  });
  dlg.addEventListener("click", (e) => { if (e.target === dlg) dlg.close(); });
})();

if (ANDROID_HOST) {
  window.hostNowAndroidBack = () => {
    const dialog = document.querySelector("dialog[open]");
    if (dialog) {
      if (dialog.dispatchEvent(new Event("cancel", { cancelable: true }))) dialog.close();
      return true;
    }
    if (!$("consent-modal").classList.contains("hidden")) {
      void cancelConsent();
      return true;
    }
    if (!$("gm-view").classList.contains("hidden")) {
      closeGameMaster();
      return true;
    }
    for (const id of ["qr-fullscreen", "webview-modal", "sessions-sheet", "details-sheet"]) {
      const layer = $(id);
      if (!layer.classList.contains("hidden")) {
        layer.classList.add("hidden");
        return true;
      }
    }
    if (state.projector) {
      $("projector-btn").click();
      return true;
    }
    return false;
  };
}

// Initial load & live 2-second status polling
fetchState();
setInterval(fetchState, 2000);
