// Library and dashboard. A site's last successful connection is a starting
// point for the editor. Polls must never overwrite a choice made in this tab.
const profile = id => Object.hasOwn(state.profiles,id) ? state.profiles[id] : {};
let connectionSite;
function restoreConnection() {
  const id = state.selectedSiteId;
  if (connectionSite === id || state.active) return;
  connectionSite = id;
  const saved = profile(id);
  state.mode = saved.mode === "tunnel" ? "tunnel" : "lan";
  selectAddress(saved.lan_ip || "");
  renderLANSelector();
}
function selectAddress(ip) {
  const sel = $("lan-ip-select");
  if (ip && ![...sel.options].some(o=>o.value===ip)) sel.add(new Option(ip,ip));
  sel.value = ip;
}

function appKind(site) {
  switch (site.site_id) {
    case "smart-cafe": case "counter-orders": case "hello-site":
      return ["cafe",t("Store","ร้านค้า")];
    case "live-presence": return ["live",t("Live room","ห้องกิจกรรม")];
    case "event-registration": return ["live",t("Event","อีเวนต์")];
    case "class-check-in": return ["form",t("Classroom","ห้องเรียน")];
    case "survey-studio": return ["form",t("Survey Studio","สร้างแบบสอบถาม")];
    case "event-survey": return ["form",t("Survey","แบบฟอร์ม")];
    case "pair-garden": case "party-quiz-battle": return ["game",t("Game","เกม")];
  }
  if (site.type === "party_game") return ["game",t("Game","เกม")];
  if (site.type === "static") return ["live",t("Website","เว็บไซต์")];
  return ["form",t("App","แอป")];
}

function matchingApps(search) {
  return state.sites.filter(s => [siteDisplayName(s),s.site_id,s.type,appKind(s)[1],profile(s.site_id).brand_name]
    .some(v=>v?.toLowerCase().includes(search)))
    .sort((a,b)=>Number(!!profile(b.site_id).pinned)-Number(!!profile(a.site_id).pinned));
}

function appLabel(site) {
  if (!site) return "";
  const name = siteDisplayName(site), brand = profile(site.site_id).brand_name;
  return brand && brand !== name ? brand + " · " + name : name;
}

function renderQuickChoice(site,choice) {
  const p = profile(site?.site_id);
  $("topbar-sub").textContent = interruptedRun() ? t("Resume a round","กู้รอบเดิม") : t("Quick launch","เปิดด่วน");
  choice.textContent = site ? p.brand_name || siteDisplayName(site) : t("Choose an app","เลือกแอปเพื่อเริ่ม");
  choice.title = site ? appLabel(site) : choice.textContent;
  $("quick-panel").dataset.scene = site ? appKind(site)[0] : "form";
  const blocked = !state.connected || state.starting || state.importing || !!state.pendingPreviewId;
  $("brand-open").disabled = blocked || !state.sites.some(s=>s.status==="ready");
  $("menu-shortcut").hidden = !ANDROID_HOST && state.platform !== "windows";
  for (const id of ["menu-pin","menu-brand","menu-shortcut"]) $(id).disabled = blocked || site?.status !== "ready";
  $("menu-pin").setAttribute("aria-pressed", String(!!p.pinned));
  $("menu-pin").querySelector("span").textContent = p.pinned ? t("Unpin","เลิกปักหมุด") : t("Pin to top","ปักหมุดไว้บนสุด");
  document.querySelectorAll("#extras [data-forward]").forEach(b=>b.disabled=$(b.dataset.forward).disabled);
}

function selectApp(id,reveal=false) {
  state.selectedSiteId = id;
  if (reveal) {
    document.dispatchEvent(new Event("hostnow:select"));
    setLibrary(false);
    toggleSearch(false);
  }
  renderSitesView();
  if (reveal) {
    $("hostnow-btn").focus({preventScroll:true});
    window.scrollTo(0,0);
  }
}

function renderRows(visible,locked) {
  const list = $("sites-list");
  // Keep just the values affecting the rows, not a duplicate of their HTML and SVG.
  const signature = JSON.stringify([uiLanguage, locked, state.hostStatus, state.selectedSiteId, visible.map(s => {
    const p = profile(s.site_id);
    return [s.site_id, s.type, s.status, s.name, s.max_sessions, p.pinned, p.brand_name, !!interruptedRun(s.site_id)];
  })]);
  if (list.rendered === signature) return;
  const focus = document.activeElement, row = focus?.closest(".site-card")?.dataset.siteId;
  const html = visible.map(s=>{
    const id = s.site_id, p = profile(id), picked = id === state.selectedSiteId;
    const name = escapeHTML(siteDisplayName(s)), pinned = !!p.pinned;
    const label = p.brand_name ? escapeHTML(p.brand_name) : name;
    const hint = s.status !== "ready" ? t("Needs recovery","รอกู้คืน") :
      interruptedRun(id) ? t("Interrupted round","รอกู้รอบเดิม") :
      p.brand_name && label!==name ? name : s.site_id === "hello-site" && s.name.includes("Cafe")
        ? t("Legacy café","ร้านรุ่นเดิม") : "";
    const kind = appKind(s)[1], capacity = Number(s.max_sessions)+" "+t("guests","คน");
    const action = interruptedRun(id) ? t("Resume ","กู้รอบ ") : t("Start hosting ","เปิดโฮสต์ ");
    const pinText = (pinned ? t("Unpin ","เลิกปักหมุด ") : t("Pin ","ปักหมุด ")) + label;
    const manage = t("Manage ","จัดการ ") + label;
    const available = s.status==="ready" && !locked && state.hostStatus==="offline";
    return `<article class="site-card${picked?" selected":""}${pinned?" pinned":""}" data-site-id="${escapeHTML(id)}">
      <button type="button" class="site-card-left" aria-pressed="${picked}" title="${name}" ${locked?"disabled":""}>
        ${art.tile(id,s.type)}
        <span class="site-info"><span class="site-name" dir="auto">${label}</span>
        ${hint?`<small>${hint}</small>`:""}
        <small class="compact-meta">${kind} · ${t("Up to ","สูงสุด ")}${capacity}</small></span>
      </button>
      <span class="site-kind">${kind}</span>
      <span class="site-limit" title="${t("Guest limit","จำนวนผู้เข้าร่วมสูงสุด")}">${art.icon("guests")}${capacity}</span>
      <button type="button" class="site-pin" aria-pressed="${pinned}" title="${pinText}" aria-label="${pinText}" ${available?"":"disabled"}>${art.icon("star")}</button>
      <button type="button" class="run" aria-label="${action+label}" title="${action+label}" ${available?"":"disabled"}>${art.icon("play")}</button>
      <button type="button" class="site-more" title="${manage}" aria-label="${manage}" aria-haspopup="dialog" ${locked?"disabled":""}>${art.icon("more")}</button>
    </article>`;
  }).join("");
  list.rendered = signature;
  list.innerHTML = html;
  if (row) [...list.children].find(el=>el.dataset.siteId===row)?.querySelector("."+focus.classList[0])?.focus({preventScroll:true});
}

$("sites-list").onclick = event=>{
  const button = event.target.closest("button");
  if (!button || button.disabled || state.starting) return;
  const id = button.closest(".site-card").dataset.siteId;
  const site = state.sites.find(s=>s.site_id===id);
  if (!site) return;
  if (button.matches(".site-pin")) return togglePin(id);
  if (button.matches(".site-card-left") && site.status==="ready") return selectApp(id,true);
  selectApp(id);
  if (button.matches(".run")) return prepareStart();
  $("menu-name").textContent = siteDisplayName(site);
  $("menu-id").textContent = site.site_id + " · v" + site.version;
  $("menu-art").innerHTML = art.tile(site.site_id,site.type);
  appMenu.dataset.id = id;
  appMenu.showModal();
};

async function togglePin(id) {
  const pinned = !profile(id).pinned;
  try {
    await api("/api/admin/pin/"+encodeURIComponent(id),{method:"PUT",json:{pinned}});
    await fetchState(true);
    showToast(pinned?t("Pinned to the top.","ปักหมุดไว้บนสุดแล้ว"):t("Unpinned.","เลิกปักหมุดแล้ว"));
  } catch { showToast(t("Could not save favorite.","บันทึกการปักหมุดไม่สำเร็จ")); }
}
$("menu-pin").onclick = ()=>togglePin(appMenu.dataset.id);

function setLibrary(on) {
  $("home-page").classList.toggle("library-mode",on);
  $("home-title").hidden=on;
  for(const [id,current] of [["home-link",!on],["apps-link",on]]) {
    $(id).classList.toggle("on",current);
    if(current) $(id).setAttribute("aria-current","page");
    else $(id).removeAttribute("aria-current");
  }
  window.scrollTo(0,0);
}
$("home-link").onclick = ()=>{setLibrary(false);toggleSearch(false);};
$("apps-link").onclick = ()=>setLibrary(true);
$("extras-link").onclick = ()=>$("extras").showModal();
document.querySelectorAll("[data-close]").forEach(b=>b.onclick=()=>b.closest("dialog").close());
document.querySelectorAll("[data-forward]").forEach(b=>b.onclick=()=>{
  b.closest("dialog")?.close();
  $(b.dataset.forward).click();
});

function backupLabel(id) {
  const value = state.latest[id], plan = state.backups[id];
  if(plan?.failed) return t("Failed","ไม่สำเร็จ");
  if(!value) return plan?.minutes>=0 ? t("Pending","รอสำรอง") : t("No copy","ยังไม่มี");
  const d = new Date(value), today = d.toDateString()===new Date().toDateString();
  return (today ? t("Today ","วันนี้ ") : "")+d.toLocaleString(t("en-GB","th-TH"),today ?
    {hour:"2-digit",minute:"2-digit"} : {day:"numeric",month:"short"});
}

function renderMetrics(check) {
  const id = state.active?.site_id || state.selectedSiteId, h = state.health;
  const power = ANDROID_HOST ? deviceGuard.batteryPct : h.battery;
  const plugged = ANDROID_HOST ? deviceGuard.charging : h.on_power;
  const battery = power != null && power>=0 && power<=100 ? power+"%" : plugged ? t("AC power","เสียบปลั๊ก") : "—";
  $("home-power").classList.toggle("charging",!!plugged && battery.endsWith("%"));
  $("home-power").title = plugged ? t("Plugged in","เสียบชาร์จ") : "";
  const disk = h.free_bytes == null ? "—" : (h.free_bytes/1e9).toFixed(1)+" GB";
  const backup = check.site ? backupLabel(id) : "—";
  for(const [k,value,warn] of [["home-power",battery,check.rows[1][3]],["home-space",disk,check.rows[2][3]]]) {
    $(k).textContent = value;
    $(k).parentNode.classList.toggle("attention",!!warn);
  }
  $("auto-badge").textContent = backup;
  $("auto-open").setAttribute("aria-label",t("Manage auto backup. Last backup ","จัดการสำรองอัตโนมัติ สำรองล่าสุด ")+backup);
  $("auto-open").title = check.site ? t("Manage auto backup","ตั้งค่าการสำรองอัตโนมัติ") + (state.latest[id]?" · "+localTimestamp(state.latest[id]):"") : t("Read-only app","แอปแบบอ่านอย่างเดียว");
  if(!state.active) return;
  const a=state.active, proc=state.process||{};
  const seconds=Math.max(0,Math.floor((Date.now()-Date.parse(a.started_at))/1000));
  const time=elapsedClock(seconds);
  const cpu=proc.cpu_percent==null?"—":proc.cpu_percent.toFixed(1)+"%";
  const ram=proc.ram_bytes==null?"—":displaySpace(proc.ram_bytes);
  const ramLabel=proc.peak?t("Peak RAM","RAM สูงสุด"):"RAM";
  const items=[[t("Uptime","เปิดมาแล้ว"),time],["CPU",cpu],[ramLabel,ram]];
  $("live-metrics").innerHTML='<strong>'+art.icon("pulse")+t("Host Monitor","สถานะโฮสต์")+art.icon("right")+'</strong>'+
    items.map(([label,val])=>'<span>'+label+'<b>'+val+'</b></span>').join("");
  const connection=a.mode==="lan"?"LAN":"Cloudflare";
  $("monitor-network").textContent=(a.local_only&&!a.auto_lan?"":connection+" · ")+hostLabel();
  $("monitor-network").classList.toggle("attention",!state.connected || (!canShare() && (!a.local_only || !!a.auto_lan)));
  const metrics=[
    [a.online_guests==null?t("Active in last min","ใช้งานใน 1 นาที"):t("Online now","ออนไลน์ตอนนี้"),a.online_guests??a.recent_guests],
    [t("Uptime","เปิดมาแล้ว"),time],["CPU",cpu],[ramLabel,ram],
    [t("↓ Received","↓ รับข้อมูล"),displaySpace(a.received_bytes)],[t("↑ Sent","↑ ส่งข้อมูล"),displaySpace(a.sent_bytes)],
    [t("Free space","พื้นที่ว่าง"),displaySpace(h.free_bytes),check.rows[2][3]],
    [t("Battery","แบตเตอรี่"),battery,check.rows[1][3]]
  ];
  $("monitor-grid").innerHTML=metrics.map(([k,v,warn])=>'<div><dt>'+k+'</dt><dd class="'+(warn?'attention':'')+'">'+v+'</dd></div>').join("");
  const failed=state.backups[id]?.failed;
  $("monitor-copy").textContent=(failed?t("Last attempt failed · ","ครั้งล่าสุดไม่สำเร็จ · "):"")+
    (state.latest[id]?localTimestamp(state.latest[id]):failed?t("No copy","ยังไม่มีสำเนา"):backupLabel(id));
  $("monitor-copy").classList.toggle("attention",!!failed);
  $("monitor-note").textContent=(!state.connected?t("Last known values. ","แสดงค่าก่อนขาดการเชื่อมต่อ "):"")+
    (a.online_guests==null?t("Recent sessions are estimated from requests. ","นับเซสชันที่ส่งคำขอในนาทีล่าสุดแทนจำนวนออนไลน์ "):"")+
    t("CPU and RAM cover the HostNow process. Guest traffic includes local previews since starting or resuming. A dash means no reading.",
      "CPU และ RAM ของโปรเซส HostNow ยอดรับส่งรวมการทดลองในเครื่องตั้งแต่เปิดหรือกู้รอบนี้ ขีดหมายถึงยังไม่มีข้อมูล");
}


function renderActivity() {
  const recent = state.sites.filter(s=>profile(s.site_id).last_used).sort((a,b)=>
    Date.parse(profile(b.site_id).last_used)-Date.parse(profile(a.site_id).last_used));
  const entry = (time,message)=>`<li><time>${escapeHTML(time)}</time>${escapeHTML(message)}</li>`;
  const none = `<li>${t("No events yet.","ยังไม่มีเหตุการณ์")}</li>`;
  $("recent-launches").innerHTML = recent.map(s=>entry(localTimestamp(profile(s.site_id).last_used),siteDisplayName(s))).join("") || none;
  $("recent-events").innerHTML = state.logs.slice().reverse().map(l=>entry(l.time,t(l.message,l.message_th||l.message))).join("") || none;
}
$("activity-open").onclick = ()=>{
  $("activity").showModal();
  renderActivity();
  void fetchState(true);
};

// A shortcut can be launched by another program. It is only a selection,
// never permission to expose a site, displace a host or discard a recovery.
$("menu-shortcut").onclick = async ()=>{
  const id = appMenu.dataset.id, site = state.sites.find(s=>s.site_id===id);
  if(!site) return;
  const name = profile(id).brand_name || siteDisplayName(site);
  if(ANDROID_HOST) {
    location.assign("/_android/shortcut?"+new URLSearchParams({site:id,name}));
    return;
  }
  const ok = await confirmAction({title:t("Add desktop shortcut?","เพิ่มทางลัดบนเดสก์ท็อปหรือไม่"),
    message:t("Open HostNow with this app selected. Review the connection before starting.","เปิด HostNow พร้อมแอปนี้ แล้วตรวจเครือข่ายก่อนเริ่มโฮสต์")+" · "+name,
    danger:false,confirmLabel:t("Add shortcut","เพิ่มทางลัด")});
  if(!ok) return;
  try {
    await api("/api/admin/shortcut/"+encodeURIComponent(id),{method:"POST"});
    showToast(t("Shortcut added to the desktop.","เพิ่มทางลัดบนเดสก์ท็อปแล้ว"));
  } catch(e) {
    showToast(e.message==="shortcut exists" ? t("Shortcut already exists.","มีทางลัดนี้อยู่แล้ว") : t("Could not create shortcut.","สร้างทางลัดไม่สำเร็จ"));
  }
};

let pendingShortcut = new URLSearchParams(location.hash.slice(1)).get("quick");
if(pendingShortcut) history.replaceState(null,"",location.pathname+location.search);
function reviewShortcut() {
  if(!pendingShortcut || !state.connected || state.starting || state.importing || state.pendingPreviewId || document.querySelector("dialog[open]")) return;
  const id = pendingShortcut;
  pendingShortcut = null;
  window.hostNowFirstLaunch=false;
  document.dispatchEvent(new Event("hostnow:shortcut"));
  if(state.active) return showToast(t("A host is already running.","มีโฮสต์ทำงานอยู่แล้ว"));
  if(!state.sites.some(s=>s.site_id===id && s.status==="ready")) return showToast(t("App unavailable.","ไม่พบแอปที่พร้อมใช้งาน"));
  selectApp(id,true);
  openHealth({site:id,run:interruptedRun(id)});
}
window.hostNowShortcut = id=>{
  if(!/^[a-z0-9][a-z0-9_-]{0,63}$/.test(id)) return false;
  pendingShortcut = id;
  reviewShortcut();
  return true;
};
document.addEventListener("hostnow:statechange", reviewShortcut);
setLibrary(false);
void fetchState();
