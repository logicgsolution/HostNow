const languageSelect = document.getElementById("language");
const languageKey = "hostnow-demo-language";
const labels = [...document.querySelectorAll("[data-th]")].map(element => ({ element, english: element.textContent }));
let language = "en";
let session;
let updated;
let error;
let loading = false;

const t = (english, thai) => language === "th" ? thai : english;

function render() {
  document.documentElement.lang = language;
  languageSelect.value = language;
  languageSelect.setAttribute("aria-label", t("Language", "ภาษา"));
  for (const { element, english } of labels) element.textContent = t(english, element.dataset.th);
  document.getElementById("role").textContent = session
    ? (session.role === "GUEST" ? t("Guest", "ผู้เข้าร่วม") : session.role)
    : (loading ? t("Checking…", "กำลังตรวจสอบ…") : "-");
  const status = document.getElementById("status-msg");
  if (loading) status.textContent = t("Loading session…", "กำลังโหลดข้อมูลเซสชัน…");
  else if (error) status.textContent = t(`Could not load the session (${error}).`, `ไม่สามารถโหลดเซสชันได้ (${error})`);
  else if (updated) status.textContent = `${t("Last updated", "อัปเดตล่าสุด")} · ${updated.toLocaleTimeString(t("en-US", "th-TH"))}`;
}

async function loadSession() {
  if (loading) return;
  loading = true;
  error = null;
  render();
  try {
    const res = await fetch("/_hostnow/api/session", { credentials: "same-origin" });
    if (!res.ok) {
      throw new Error(`HTTP ${res.status}`);
    }
    const data = await res.json();
    session = data;
    document.getElementById("site-name").textContent = data.site_name || "HostNow Demo";
    document.getElementById("guests").textContent = String(data.active_guests);
    document.getElementById("session-id").textContent = data.session_id;
    document.getElementById("run-id").textContent = data.run_id;
    updated = new Date();
  } catch (err) {
    error = err.message;
  } finally {
    loading = false;
    render();
  }
}

document.getElementById("refresh-btn").addEventListener("click", loadSession);
try { language = localStorage.getItem(languageKey) === "th" ? "th" : "en"; } catch {}
languageSelect.addEventListener("change", () => {
  language = languageSelect.value === "th" ? "th" : "en";
  try { localStorage.setItem(languageKey, language); } catch {}
  render();
});
loadSession();
