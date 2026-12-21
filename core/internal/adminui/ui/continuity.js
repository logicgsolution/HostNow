// Dashboard-only controls. Suggestions never change an exposure mode on their own.
const healthDialog = $("health-dialog");
let preflight = null;

function interruptedRun(id = state.selectedSiteId) {
  return state.recovery.find(r => r.site_id === id);
}
function localTimestamp(value) {
  return new Date(value).toLocaleString(t("en-GB","th-TH"), {dateStyle:"medium", timeStyle:"medium"});
}
function displaySpace(n) {
  if (n == null) return t("Unavailable","ไม่พบข้อมูล");
  const i = n < 1024 ? 0 : Math.min(4, Math.floor(Math.log(n)/Math.log(1024)));
  return (n / 1024 ** i).toFixed(i ? 1 : 0) + " " + ["B","KiB","MiB","GiB","TiB"][i];
}

function readiness() {
  const h = state.health, pin = $("lan-ip-select").value;
  const local = pin === "127.0.0.1", internet = state.mode === "tunnel";
  const missing = pin && !local && !state.lanIPs.includes(pin);
  const available = ANDROID_HOST && deviceGuard.network !== "unknown" ? deviceGuard.validated : h.has_route;
  const offline = ANDROID_HOST && deviceGuard.network === "none";
  const canSuggestWeb = !offline && available && h.tunnel_available;
  const suggested = h.private_ip ? "lan" : canSuggestWeb ? "tunnel" : "local";
  const selected = internet ? "tunnel" : local ? "local" : "lan";
  const names = {lan:t("Local Wi-Fi","Wi-Fi เดียวกัน"),tunnel:t("Internet","อินเทอร์เน็ต"),local:t("This device","เครื่องนี้")};
  const reason = suggested === "lan"
    ? t("A private network is available. Guests can join on the same Wi-Fi or hotspot without Internet access.",
        "พบเครือข่ายส่วนตัว ผู้ร่วมงานที่ใช้ Wi-Fi หรือฮอตสปอตเดียวกันสแกน QR ได้โดยไม่ต้องใช้อินเทอร์เน็ต")
    : suggested === "tunnel"
    ? t("No private LAN detected. Cloudflare can create a public link when you start. Mobile data may be used.",
        "ไม่พบ LAN ส่วนตัว เมื่อเลือกอินเทอร์เน็ตแล้วเปิดโฮสต์ Cloudflare จะสร้างลิงก์สาธารณะ อาจใช้เน็ตมือถือ")
    : t("Try the app here. To invite others, connect to Wi-Fi or enable a hotspot.",
        "ทดลองใช้แอปบนเครื่องนี้ก่อนได้ หากจะเชิญคนอื่นให้เชื่อมต่อ Wi-Fi หรือเปิดฮอตสปอต");
  const apply = selected !== suggested || (selected === "lan" && !!missing);
  const warnings = [];
  let blocked = false;
  const warn = (msg,stop = false) => { warnings.push(msg); blocked ||= stop; };
  if (internet && !h.tunnel_available) warn(t("Cloudflared is missing. Install it or choose Wi-Fi.", "ไม่พบ cloudflared ให้ติดตั้งหรือเลือก Wi-Fi"),true);
  else if (internet && !available) warn(t("Internet access is unconfirmed. Check the network before opening a public link.", "ยังยืนยันอินเทอร์เน็ตไม่ได้ ตรวจเครือข่ายก่อนเปิดลิงก์สาธารณะ"));
  else if (!internet && missing) warn(t("The selected IP is offline. Select a different address.", "IP ที่เลือกใช้ไม่ได้แล้ว กรุณาเปลี่ยนที่อยู่ IP"),true);
  else if (!internet && !pin && !h.private_ip) warn(t("No private LAN yet. Automatic mode will share as soon as one is available.", "ยังไม่พบ LAN ส่วนตัว โหมดอัตโนมัติจะแชร์ทันทีเมื่อพบเครือข่าย"));
  const netWarn = !!warnings.length;
  const pct = ANDROID_HOST ? deviceGuard.batteryPct : h.battery;
  const charging = ANDROID_HOST ? deviceGuard.charging : h.on_power;
  const batteryKnown = pct != null && pct >= 0 && pct <= 100;
  const lowBattery = batteryKnown && !charging && pct < 15;
  if (lowBattery) warn(t("Battery is low. Connect a charger.", "แบตเตอรี่ต่ำ ควรต่อสายชาร์จ"));
  const lowSpace = h.free_bytes != null && h.free_bytes < 256 * 1024 ** 2;
  if (lowSpace) warn(t("Free up disk space. Verifying backups needs temporary space.", "ควรเพิ่มพื้นที่ว่าง ระบบต้องใช้พื้นที่ชั่วคราวเพื่อทดสอบกู้สำเนา"));
  const site = state.sites.find(s => s.site_id === state.selectedSiteId);
  const full = !!site?.store_limit_mb && site.store_bytes >= site.store_limit_mb * 1024 ** 2;
  if (full) warn(t("App data is at its limit. New writes may fail.", "ข้อมูลแอปถึงขีดจำกัด อาจบันทึกข้อมูลเพิ่มไม่ได้"));
  const plan = state.backups[state.selectedSiteId];
  if (plan?.failed) warn(t("The last backup failed. Review local history.", "สำรองครั้งล่าสุดไม่สำเร็จ ตรวจประวัติในเครื่อง"));
  const connection = internet ? (h.tunnel_available ? t("Internet · public link","อินเทอร์เน็ต · ลิงก์สาธารณะ") : t("Tunnel unavailable","Tunnel ไม่พร้อม"))
    : local ? t("This device only","เครื่องนี้เท่านั้น") : (pin || h.private_ip || t("Waiting for Wi-Fi","รอ Wi-Fi"));
  const rows = [
    ["wifi",t("Connection","ช่องทางเข้าร่วม"),connection,netWarn],
    ["battery",t("Battery","แบตเตอรี่"),batteryKnown ? pct + "%" + (charging?t(" · plugged in"," · เสียบชาร์จ"):"") : t("Not reported","ไม่มีข้อมูล"),lowBattery],
    ["data",t("Free space","พื้นที่ว่าง"),displaySpace(h.free_bytes),lowSpace],
  ];
  if (site?.has_store && site.store_limit_mb) rows.push(["local",t("App data","ข้อมูลแอป"),displaySpace(site.store_bytes)+" / "+site.store_limit_mb+" MiB",full]);
  rows.push(["backup",t("Auto backup","สำรองอัตโนมัติ"),plan?.failed ? t("Failed","ไม่สำเร็จ") : plan?.minutes > 0 ? plan.minutes+t(" min + stop"," นาที + ตอนปิด") : plan?.minutes === 0 ? t("On stop","เมื่อหยุดโฮสต์") : t("Off","ปิด"),plan?.failed]);
  return {suggested,selected,name:names[suggested],reason,apply,warnings,blocked,rows,plan,site,connection};
}

function renderReadiness() {
  const check = readiness(), warn = check.warnings.length > 0;
  $("health-open").classList.toggle("attention",warn);
  $("health-badge").textContent = warn ? t("Review","ตรวจสอบ") : t("Health check","เช็กเครื่อง");
  $("health-open").disabled = !state.connected || state.starting;
  renderMetrics(check);
  $("auto-open").classList.toggle("enabled",check.plan?.minutes >= 0);
  $("auto-open").classList.toggle("attention",!!check.plan?.failed);
  $("auto-open").disabled = !state.connected || state.starting || state.importing || !check.site || !["ready","needs_recovery"].includes(check.site.status);
  $("live-failure").classList.toggle("hidden",!state.active || !state.backups[state.active.site_id]?.failed);
  const smart = $("smart-choice");
  smart.classList.toggle("hidden",!check.apply);
  smart.disabled = state.starting;
  smart.querySelector("span").textContent = t("Recommended · Use ","แนะนำ · ใช้ ") + check.name;
  if (state.mode === "lan" && !$("lan-ip-select").value && state.health.private_ip) {
    $("mode-hint").textContent = t("Recommended for guests on the same Wi-Fi or hotspot.", "แนะนำสำหรับผู้ที่อยู่ใน Wi-Fi หรือฮอตสปอตเดียวกัน");
  }
  if (state.mode === "tunnel" && !state.health.tunnel_available) $("mode-hint").textContent = check.warnings[0];
  if (healthDialog.open) renderHealth(check);
  renderInterruptions();
}

function renderInterruptions() {
  const list = $("recovery-list");
  const parts = [];
  for (const r of state.recovery) {
    const site = state.sites.find(s=>s.site_id===r.site_id);
    if (!site) continue;
    parts.push(`<article class="resume-card">
      ${art.tile(site.site_id,site.type)}
      <div><strong>${escapeHTML(siteDisplayName(site))}</strong>
      <p>${t("Interrupted round","รอบที่ปิดผิดปกติ")} · ${escapeHTML(localTimestamp(r.started_at))}</p></div>
      <div class="resume-actions">
        <button type="button" class="text-btn" data-dismiss="${escapeHTML(r.site_id)}">${t("Dismiss","ไม่กู้รอบนี้")}</button>
        <button type="button" class="btn btn-secondary" data-resume="${escapeHTML(r.site_id)}">${t("Resume","กู้รอบเดิม")}</button>
      </div></article>`);
  }
  for (const site of state.sites) if (state.backups[site.site_id]?.failed) {
    parts.push(`<button type="button" class="smart-tip attention" data-retry="${escapeHTML(site.site_id)}">${art.icon("backup")}${escapeHTML(siteDisplayName(site))} · ${t("Backup failed. Retry","สำรองไม่สำเร็จ ลองอีกครั้ง")}</button>`);
  }
  const html = parts.join("");
  if (list.rendered !== html) { list.innerHTML = html; list.rendered = html; }
}

$("recovery-list").onclick = async event => {
  const button = event.target.closest("button");
  if (!button || state.starting || !state.connected || state.importing) return;
  if (button.dataset.retry) return openHistory(button.dataset.retry);
  const run = interruptedRun(button.dataset.resume || button.dataset.dismiss);
  if (!run) return;
  if (button.dataset.resume) {
    $("search-sites").value = "";
    state.selectedSiteId = run.site_id;
    restoreConnection();
    renderSitesView();
    return prepareStart();
  }
  const ok = await confirmAction({
    title:t("Dismiss this recovery?","เลิกกู้รอบนี้หรือไม่"),
    message:t("Saved data will remain. Starting a new round can clear data marked as per-round. You can back up the app first.",
      "ข้อมูลที่บันทึกไว้ยังอยู่ แต่การเริ่มรอบใหม่อาจล้างข้อมูลที่เก็บเฉพาะรอบ คุณสามารถสำรองแอปก่อนตัดสินใจได้"),
    confirmLabel:t("Dismiss recovery","ไม่กู้รอบนี้")
  });
  if (!ok) return;
  try { await api("/api/admin/recovery/dismiss",{method:"POST",json:{site_id:run.site_id,run_id:run.run_id}}); }
  catch { showToast(t("Could not dismiss this round.","ปิดคำขอกู้รอบนี้ไม่ได้")); }
  await fetchState(true);
};

function useSuggestion() {
  const {suggested} = readiness();
  state.mode = suggested === "tunnel" ? "tunnel" : "lan";
  $("lan-ip-select").value = suggested === "local" ? "127.0.0.1" : "";
  renderLANSelector();
}
$("smart-choice").onclick = $("smart-apply").onclick = useSuggestion;

function renderHealth(check) {
  $("smart-title").textContent = t("Recommended · ","แนะนำ · ") + check.name;
  $("smart-reason").textContent = check.reason;
  $("smart-apply").hidden = !check.apply;
  $("smart-apply").textContent = t("Use ","เลือก ") + check.name;
  $("health-rows").innerHTML = check.rows.map(([icon,k,v,flag]) =>
    `<div class="check-row${flag?" attention":""}">${art.icon(icon)}<span>${k}</span><strong>${escapeHTML(v)}</strong></div>`).join("");
  $("health-app").textContent = appLabel(check.site);
  const alerts = check.warnings.slice();
  if (preflight && !check.blocked && state.mode === "tunnel") alerts.unshift(t(
    "Starting will create a public Internet link via Cloudflare. Anyone with the link can join.",
    "การเปิดโฮสต์จะสร้างลิงก์สาธารณะผ่าน Cloudflare ใครที่มีลิงก์ก็เข้าร่วมได้"));
  $("health-warning").textContent = alerts.join(" ");
  const r = preflight?.run;
  $("health-resume").classList.toggle("hidden", !r);
  if (r) $("health-resume").textContent = siteDisplayName(check.site || {name:r.site_id}) + " · " + localTimestamp(r.started_at)
    + t(" · Resume saved data with a new QR. Guests must join again.", " · กู้ข้อมูลที่บันทึกไว้พร้อม QR ใหม่ ผู้ร่วมงานต้องสแกนอีกครั้ง")
    + (r.frozen ? t(" Writes stay paused."," ยังพักรับข้อมูลอยู่") : "");
  $("health-done").textContent = !preflight || check.blocked ? t("Done","ปิด") :
    (r ? t("Resume","กู้รอบเดิม") : t("Start hosting","เปิดโฮสต์")) + (state.mode === "tunnel" ? t(" · Public"," · สาธารณะ") : "");
  $("health-done").disabled = !state.connected || state.starting;
}
function openHealth(request = null) {
  preflight = request;
  $("health-report").hidden = !!request;
  renderHealth(readiness());
  healthDialog.showModal();
}
$("health-open").onclick = () => { openHealth(); resumeState(); };
$("health-close").onclick = () => healthDialog.close();
const reportDialog = $("system-report");
let reportData, reportRequest;
function elapsedClock(seconds) {
  return [Math.floor(seconds/3600),Math.floor(seconds/60)%60,seconds%60].map(v=>String(v).padStart(2,"0")).join(":");
}
async function refreshReport() {
  reportRequest?.abort();
  const request = reportRequest = new AbortController();
  const timer = setTimeout(()=>request.abort(),5000);
  $("report-copy").disabled = true;
  $("report-notice").textContent = t("Checking…","กำลังตรวจ…");
  try {
    const d = await api("/api/admin/diagnostics",{signal:request.signal});
    if (request !== reportRequest) return;
    const events = {
      started:t("Host started","เปิดโฮสต์"), resumed:t("Round resumed","กู้รอบเดิม"),
      start_failed:t("Start failed","เปิดไม่สำเร็จ"), stopped:t("Host stopped","หยุดโฮสต์"),
      stop_failed:t("Incomplete stop","หยุดไม่สมบูรณ์"), lan_down:t("LAN lost","ขาดการเชื่อมต่อ LAN"),
      lan_bind_failed:t("Cannot use LAN address","ใช้ที่อยู่ LAN ไม่ได้"), lan_restored:t("LAN restored","เชื่อม LAN แล้ว"),
      tunnel_down:t("Tunnel lost","Tunnel หลุด"), tunnel_restored:t("Tunnel restored","เชื่อม Tunnel แล้ว"),
      verified:t("Trial restore passed","ทดสอบกู้สำเร็จ"), verify_failed:t("Check failed","ตรวจสำเนาไม่สำเร็จ"),
      backup_failed:t("Backup failed","สำรองไม่สำเร็จ"), backup_saved:t("Verified backup saved","สำรองและตรวจสำเร็จ")
    };
    $("report-platform").textContent = "HostNow · " + d.platform;
    $("report-stats").innerHTML = [
      [t("Core uptime","เวลาเปิดระบบ"),elapsedClock(d.uptime_seconds)],
      [t("Go heap","หน่วยความจำ Go heap"),displaySpace(d.go_heap_bytes)],
      [t("Goroutines","งานย่อยของ Go"),d.goroutines]
    ].map(([label,value])=>`<div class="check-row"><span>${label}</span><strong>${escapeHTML(String(value))}</strong></div>`).join("");
    $("report-events").innerHTML = (d.events || []).slice().reverse().map(e=>
      `<li><time>+${elapsedClock(e.second)}</time><span>${escapeHTML(events[e.code]||e.code)}</span></li>`
    ).join("") || `<li>${t("No events yet","ยังไม่มีเหตุการณ์")}</li>`;
    $("report-events").scrollTop = 0;
    reportData = JSON.stringify(d,null,2);
    $("report-notice").textContent = "";
    $("report-copy").disabled = false;
  } catch {
    if (request === reportRequest) $("report-notice").textContent = t("No reply. Refresh to retry.","ยังไม่ได้รับข้อมูล กดอัปเดตเพื่อลองอีกครั้ง");
  } finally { clearTimeout(timer); }
}
$("live-report").onclick = $("health-report").onclick = () => {
  for (const id of ["report-platform","report-stats","report-events"]) $(id).replaceChildren();
  reportDialog.showModal();
  void refreshReport();
};
$("report-close").onclick = () => reportDialog.close();
reportDialog.onclose = () => {reportRequest?.abort(); reportRequest = reportData = null;};
$("report-refresh").onclick = refreshReport;
$("report-copy").onclick = async () => {
  if (!reportData) return;
  try {
    await navigator.clipboard.writeText(reportData);
    $("report-notice").textContent = t("Copied to clipboard.","คัดลอกรายงานแล้ว");
  } catch { $("report-notice").textContent = t("Clipboard unavailable on this device.","เครื่องนี้ไม่อนุญาตให้คัดลอก"); }
};
$("health-done").onclick = () => {
  const request = preflight && startSignature(preflight.site,preflight.run);
  healthDialog.close();
  if (request && !readiness().blocked) void prepareStart(request);
};

function startSignature(site,run) {
  return JSON.stringify([site,run?.run_id,state.mode,$("lan-ip-select").value,readiness().warnings]);
}

async function prepareStart(approved = null) {
  if (!state.connected || !state.selectedSiteId || state.starting || state.active || state.importing || state.pendingPreviewId) return;
  const site = state.selectedSiteId, run = interruptedRun();
  if (approved && approved !== startSignature(site,run)) return;
  state.starting = true;
  try {
    await fetchState(true);
    if (!state.connected || state.active || state.hostStatus !== "offline" || site !== state.selectedSiteId ||
        run?.run_id !== interruptedRun()?.run_id || readiness().site?.status !== "ready") return;
    const check = readiness();
    if (site === "moon-village" && check.site.version === "1.0.0") {
      // The older player page expects the full role map in the recap.
      // Offer the bundled update through the standard consent dialog.
      const preview = await api("/api/admin/starters/moon-village", {method:"POST"});
      showImportConsent(preview);
      return;
    }
    if (check.blocked || ((check.warnings.length || run || state.mode === "tunnel") && approved !== startSignature(site,run))) {
      openHealth({site,run});
      return;
    }
    const info = await api("/api/admin/start", {method:"POST",json:{
      site_id:site, mode:state.mode, lan_ip:state.mode === "lan" ? $("lan-ip-select").value : "", resume_id:run?.run_id
    }});
    showToast(run ? (info.local_only ? t("Round resumed locally.","กู้รอบเดิมในเครื่องแล้ว") : t("Round resumed. Share the new QR.","กู้รอบแล้ว กรุณาแชร์ QR ใหม่")) :
      info.local_only ? t("Hosting on this device.","เปิดโฮสต์ในเครื่องแล้ว") : t("Your host is ready.","เปิดโฮสต์สำเร็จ พร้อมสแกน QR"));
  } catch (err) {
    showToast(t("Could not start. ","เปิดโฮสต์ไม่สำเร็จ ") + err.message);
  } finally {
    state.starting = false;
    render();
    if (!healthDialog.open) await fetchState(true);
  }
}

const historyDialog = $("auto-dialog");
const minutes = $("auto-minutes"), keep = $("auto-keep"), historyStatus = $("auto-status");
let backupSite, savedPlan, backupBusy = false;

function scheduleChanged() {
  return savedPlan && (Number(minutes.value) !== savedPlan.minutes || Number(keep.value) !== savedPlan.keep);
}
function refreshSchedule() {
  const changed = scheduleChanged();
  $("auto-save").disabled = !changed || backupBusy;
  $("auto-now").disabled = !!changed || backupBusy || !savedPlan;
  const detail = minutes.value === "-1"
    ? t("Manual copies only. Turning off the schedule keeps existing backups.","สำรองเองได้เมื่อกดปุ่ม การปิดสำรองอัตโนมัติจะเก็บสำเนาเดิมไว้")
    : minutes.value === "0"
    ? t("Save the app and its records each time hosting stops normally.","เก็บแอปและข้อมูลเมื่อหยุดโฮสต์ตามปกติทุกครั้ง")
    : t("Save while hosting and once more on a normal stop. No open dashboard is needed.","สำรองระหว่างโฮสต์และเมื่อหยุดตามปกติ แม้ปิดหน้าควบคุมไว้");
  const trim = savedPlan?.points.filter(p=>!p.pre_update).length >= Number(keep.value);
  $("auto-explain").textContent = detail + (trim ? t(" The next backup will remove older copies beyond your limit."," เมื่อสำรองครั้งถัดไป ระบบจะลบชุดเก่าที่เกินจำนวนที่ตั้งไว้") : "");
}
minutes.onchange = keep.onchange = () => {historyStatus.textContent = ""; refreshSchedule();};

function paintHistory(plan) {
  savedPlan = plan;
  minutes.value = String(plan.minutes);
  keep.value = String(plan.keep);
  $("auto-total").textContent = plan.points.length + " · " + displaySpace(plan.points.reduce((n,p)=>n+p.bytes,0));
  $("auto-history").innerHTML = plan.points.map(point =>
    `<div class="point-row"><div><strong>${escapeHTML(localTimestamp(point.created))}</strong>
    <small>${point.pre_update?t("Before update · ","ก่อนอัปเดต · "):""}${displaySpace(point.bytes)}</small><small role="status" data-result="${point.id}"></small></div>
    <button type="button" class="text-btn" data-verify="${point.id}">${t("Verify","ตรวจสอบ")}</button>
    <button type="button" class="text-btn" data-rollback="${point.id}" ${state.active?"disabled":""}>${t("Revert app","ย้อนรุ่น")}</button>
    <button type="button" class="text-btn" data-restore="${point.id}" ${state.active?"disabled":""}>${t("Restore copy","กู้สำเนา")}</button>
    <button type="button" class="square" data-remove="${point.id}" aria-label="${t("Delete backup","ลบสำเนา")}">${art.icon("trash")}</button></div>`
  ).join("") || `<p class="history-empty">${t("No copies yet. Use Back up now to save the first one.","ยังไม่มีสำเนา กด “สำรองตอนนี้” เพื่อเก็บชุดแรก")}</p>`;
  if (state.active && plan.points.length) {
    const p = document.createElement("p");
    p.className = "history-empty";
    p.textContent = t("Stop hosting to restore a copy.","หยุดโฮสต์ก่อนกู้สำเนา");
    $("auto-history").append(p);
  }
  if (plan.failed) historyStatus.textContent = t("Last backup failed. Check disk space and retry.","สำรองครั้งล่าสุดไม่สำเร็จ ตรวจพื้นที่ว่างแล้วลองอีกครั้ง");
  refreshSchedule();
}

async function backupAction(method, suffix = "", json) {
  if (backupBusy || !historyDialog.open) return;
  backupBusy = true;
  historyDialog.setAttribute("aria-busy","true");
  historyDialog.querySelector(".guide-body").inert = true;
  $("auto-close").disabled = true;
  const restoring = suffix.endsWith("/restore") || suffix.endsWith("/rollback");
  const checking = suffix.endsWith("/verify");
  const resultLabel = checking && $("auto-history").querySelector(`[data-result="${suffix.split("/")[1]}"]`);
  if (resultLabel) resultLabel.textContent = t("Checking…","กำลังตรวจ…");
  historyStatus.textContent = restoring || checking ? t("Checking this copy…","กำลังตรวจสำเนา…") :
    method === "POST" ? t("Saving and checking a temporary restore…","กำลังสำรองและทดสอบกู้ในพื้นที่ชั่วคราว…") : t("Loading…","กำลังดำเนินการ…");
  try {
    const result = await api("/api/admin/backup/" + encodeURIComponent(backupSite) + suffix, {method,json});
    if (checking) {
      resultLabel.textContent = t("Verified · ","ผ่าน · ")+result.records+t(" records"," รายการ");
      resultLabel.className = "passed";
      historyStatus.textContent = t("Trial restore passed. Your app is unchanged.","ทดสอบกู้สำเร็จ ข้อมูลที่ใช้อยู่ยังเหมือนเดิม");
      return;
    }
    if (restoring) {
      historyDialog.close();
      showImportConsent(result);
      return;
    }
    historyStatus.textContent = method === "PUT" ? t("Schedule saved.","บันทึกการตั้งค่าแล้ว")
      : method === "POST" ? t("Backup saved and verified.","สำรองและทดสอบกู้สำเร็จ") : method === "DELETE" ? t("Copy deleted.","ลบสำเนาแล้ว") : "";
    paintHistory(result);
  } catch (error) {
    if (resultLabel) {
      resultLabel.textContent = t("Not verified","ตรวจไม่สำเร็จ");
      resultLabel.className = "attention";
    }
    historyStatus.textContent = error.code === "verify_space" ? t("Free up space for the trial restore and retry.","เพิ่มพื้นที่ว่างสำหรับทดสอบกู้ แล้วลองอีกครั้ง") :
      restoring || checking ? t("Could not verify. Check storage or try another copy.","ตรวจไม่สำเร็จ ตรวจพื้นที่ว่างหรือลองสำเนาอื่น")
      : t("Could not complete the action. Check storage and try again.","ดำเนินการไม่สำเร็จ ตรวจพื้นที่เก็บข้อมูลแล้วลองใหม่");
    historyStatus.scrollIntoView({block:"nearest"});
  } finally {
    backupBusy = false;
    historyDialog.removeAttribute("aria-busy");
    historyDialog.querySelector(".guide-body").inert = false;
    $("auto-close").disabled = false;
    refreshSchedule();
    if (method !== "GET" && !restoring && !checking) void fetchState(true);
  }
}
function openHistory(id) {
  const site = state.sites.find(s=>s.site_id===id);
  if (!site || backupBusy || state.pendingPreviewId) return;
  backupSite = id;
  savedPlan = null;
  $("auto-source").innerHTML = art.tile(site.site_id,site.type) +
    `<div><strong>${escapeHTML(siteDisplayName(site))}</strong><small>${escapeHTML(site.site_id)}</small></div>`;
  $("auto-history").replaceChildren();
  $("auto-total").textContent = "";
  minutes.value="-1";
  keep.value="5";
  refreshSchedule();
  historyDialog.showModal();
  historyDialog.querySelector(".guide-body").scrollTop=0;
  void backupAction("GET");
}
$("auto-open").onclick = () => openHistory(state.selectedSiteId);
$("transfer-auto").onclick = () => {
  $("transfer").close();
  openHistory($("transfer-site").value || state.selectedSiteId);
};
$("live-failure").onclick = $("live-auto").onclick = () => {
  $("details-sheet").classList.add("hidden");
  openHistory(state.active?.site_id);
};
$("auto-now").onclick = () => backupAction("POST");
$("auto-form").onsubmit = e => {
  e.preventDefault();
  if (scheduleChanged()) void backupAction("PUT","",{minutes:Number(minutes.value),keep:Number(keep.value)});
};
$("auto-close").onclick = () => historyDialog.close();
historyDialog.oncancel = e => { if (backupBusy) e.preventDefault(); };
$("auto-history").onclick = async event => {
  const button = event.target.closest("button");
  if (!button || backupBusy) return;
  if (scheduleChanged()) {
    historyStatus.textContent = t("Save your schedule changes first.","บันทึกการตั้งค่าก่อน");
    historyStatus.scrollIntoView({block:"nearest"});
    return;
  }
  if (button.dataset.verify) return backupAction("POST","/"+button.dataset.verify+"/verify");
  if (button.dataset.rollback && !state.active) return backupAction("POST","/"+button.dataset.rollback+"/rollback");
  const id = button.dataset.restore || button.dataset.remove;
  if (button.dataset.restore) {
    if (state.active) return;
    return backupAction("POST","/"+id+"/restore");
  }
  if (!id) return;
  const copy = savedPlan.points.find(p=>p.id===id);
  if (copy && await confirmAction({
    title:t("Delete this backup?","ลบสำเนานี้หรือไม่"),
    message:localTimestamp(copy.created)+t(" · The installed app is unchanged."," · ข้อมูลแอปที่ใช้อยู่จะคงเดิม"),
    confirmLabel:t("Delete","ลบสำเนา")
  })) void backupAction("DELETE","/"+id);
};


