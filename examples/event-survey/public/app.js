const form = document.getElementById("survey");
const button = document.getElementById("send");
const status = document.getElementById("status");
const languageSelect = document.getElementById("language");
const languageKey = "hostnow-survey-language";
const labels = {
  en: {
    language: "Language",
    title: "Event Feedback Survey",
    rating: "How satisfied were you?",
    low: "Least satisfied",
    high: "Most satisfied",
    comment: "Comments",
    optional: "(optional)",
    submit: "Submit Response",
    connecting: "Connecting to the room…",
    unavailable: "Could not connect to the room. Scan the QR code again.",
    ratingRequired: "Choose a rating before submitting.",
    sending: "Sending your response…",
    saved: "Your response was saved. Thank you!",
    frozen: "The host paused submissions. Try again when the room is open.",
    duplicate: "This room accepts one response per guest.",
    expired: "Your session expired. Scan the QR code again.",
    full: "The response store is full. Contact the organizer.",
    failed: "Could not send your response. Try again with the same answers.",
    offline: "The connection was interrupted. Try again with the same answers.",
  },
  th: {
    language: "ภาษา",
    title: "แบบสอบถามความพึงพอใจ",
    rating: "คุณพึงพอใจแค่ไหน",
    low: "น้อยที่สุด",
    high: "มากที่สุด",
    comment: "ข้อเสนอแนะ",
    optional: "(ไม่บังคับ)",
    submit: "ส่งคำตอบ",
    connecting: "กำลังเชื่อมต่อกับห้อง…",
    unavailable: "เชื่อมต่อห้องไม่สำเร็จ กรุณาสแกน QR อีกครั้ง",
    ratingRequired: "เลือกคะแนนก่อนส่งคำตอบ",
    sending: "กำลังส่งคำตอบ…",
    saved: "บันทึกคำตอบแล้ว ขอบคุณครับ",
    frozen: "โฮสต์พักรับคำตอบชั่วคราว กรุณาลองอีกครั้งเมื่อห้องเปิดรับ",
    duplicate: "ห้องนี้รับคำตอบหนึ่งครั้งต่อผู้เข้าร่วม",
    expired: "เซสชันหมดอายุ กรุณาสแกน QR อีกครั้ง",
    full: "พื้นที่เก็บคำตอบเต็ม กรุณาแจ้งผู้จัดงาน",
    failed: "ส่งคำตอบไม่สำเร็จ กรุณาลองส่งข้อมูลเดิมอีกครั้ง",
    offline: "การเชื่อมต่อขัดข้อง กรุณาลองส่งข้อมูลเดิมอีกครั้ง",
  },
};
let language = "en";
let statusKey = "connecting";
let session;
let attempt;
let sent = false;

function showStatus(key) {
  statusKey = key;
  status.textContent = key ? labels[language][key] : "";
}

function applyLanguage(choice) {
  language = choice === "th" ? "th" : "en";
  const copy = labels[language];
  document.documentElement.lang = language;
  document.title = copy.title;
  languageSelect.value = language;
  languageSelect.setAttribute("aria-label", copy.language);
  for (const item of document.querySelectorAll("[data-label]")) item.textContent = copy[item.dataset.label];
  showStatus(statusKey);
}

try { language = localStorage.getItem(languageKey) || "en"; } catch {}
applyLanguage(language);
languageSelect.addEventListener("change", () => {
  applyLanguage(languageSelect.value);
  try { localStorage.setItem(languageKey, language); } catch {}
});
form.noValidate = true;

function submissionID() {
  // getRandomValues also works for LAN guests on a plain HTTP local origin.
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = [...bytes].map((byte) => byte.toString(16).padStart(2, "0")).join("");
  return [hex.slice(0, 8), hex.slice(8, 12), hex.slice(12, 16), hex.slice(16, 20), hex.slice(20)].join("-");
}

async function connect() {
  try {
    const res = await fetch("/_hostnow/api/session", { cache: "no-store" });
    if (!res.ok) throw new Error();
    session = await res.json();
    showStatus("");
    button.disabled = false;
  } catch {
    showStatus("unavailable");
  }
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!session || sent || button.disabled) return;
  const fields = new FormData(form);
  if (!fields.has("rating")) {
    showStatus("ratingRequired");
    form.querySelector('input[name="rating"]').focus();
    return;
  }
  const body = JSON.stringify({ rating: Number(fields.get("rating")), comment: fields.get("comment") });
  if (attempt?.body !== body) attempt = { key: submissionID(), body };
  button.disabled = true;
  showStatus("sending");
  try {
    const result = await fetch("/_hostnow/api/store/responses", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-HostNow-CSRF": session.csrf_token,
        "X-HostNow-Idempotency-Key": attempt.key,
      },
      body: attempt.body,
    });
    if (result.ok) {
      sent = true;
      form.querySelectorAll("input, textarea").forEach((input) => { input.disabled = true; });
      showStatus("saved");
    } else if (result.status === 423) {
      showStatus("frozen");
    } else if (result.status === 429 && !result.headers.has("Retry-After")) {
      sent = true;
      showStatus("duplicate");
    } else if (result.status === 403) {
      showStatus("expired");
    } else if (result.status === 507) {
      showStatus("full");
    } else {
      showStatus("failed");
    }
  } catch {
    showStatus("offline");
  } finally {
    button.disabled = sent;
  }
});

connect();
