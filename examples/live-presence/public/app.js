const copy = {
  en: {
    title: "Live Room",
    language: "Language",
    online: "Online now",
    connecting: "Connecting to the room…",
    connected: "Connected",
    stopped: "The host stopped the room.",
    expired: "Your session ended. Scan the current QR code to join again.",
    disconnected: "Connection lost. Try again or scan the current QR code.",
    retry: "Try Again",
  },
  th: {
    title: "ห้องสด",
    language: "ภาษา",
    online: "ออนไลน์ตอนนี้",
    connecting: "กำลังเข้าห้อง…",
    connected: "เชื่อมต่อแล้ว",
    stopped: "เจ้าของห้องหยุดโฮสต์แล้ว",
    expired: "เซสชันสิ้นสุดแล้ว สแกน QR ปัจจุบันเพื่อเข้าร่วมอีกครั้ง",
    disconnected: "การเชื่อมต่อขาดหาย ลองอีกครั้งหรือสแกน QR ปัจจุบัน",
    retry: "ลองอีกครั้ง",
  },
};

const languageKey = "hostnow.live-presence.language";
const languageInput = document.getElementById("language");
const retry = document.getElementById("retry");
let language = "en";
let status = "connecting";
let count = null;
let socket;

try {
  if (localStorage.getItem(languageKey) === "th") language = "th";
} catch {
  // The preview may restrict storage access.
}

function render() {
  const text = copy[language];
  document.documentElement.lang = language;
  document.title = text.title;
  languageInput.setAttribute("aria-label", text.language);
  document.getElementById("title").textContent = text.title;
  document.getElementById("online-label").textContent = text.online;
  document.getElementById("count").textContent = count === null ? "–" : String(count);
  document.getElementById("status").textContent = text[status];
  retry.textContent = text.retry;
  retry.hidden = status !== "disconnected";
}

function connect() {
  status = "connecting";
  render();
  const url = new URL("/_hostnow/ws", location.href);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  const connection = new WebSocket(url);
  socket = connection;
  connection.addEventListener("message", (event) => {
    if (socket !== connection) return;
    const message = JSON.parse(event.data);
    if (message.type !== "presence" || !Number.isInteger(message.count)) return;
    count = message.count;
    status = "connected";
    render();
  });
  connection.addEventListener("close", (event) => {
    if (socket !== connection) return;
    socket = undefined;
    count = null;
    status = event.code === 4001 ? "expired" : event.code === 1001 ? "stopped" : "disconnected";
    render();
  });
}

languageInput.value = language;
languageInput.addEventListener("change", () => {
  language = languageInput.value === "th" ? "th" : "en";
  try {
    localStorage.setItem(languageKey, language);
  } catch {
    // The selected language still applies to this page.
  }
  render();
});
retry.addEventListener("click", connect);
window.addEventListener("pagehide", () => {
  const previous = socket;
  socket = undefined;
  count = null;
  previous?.close();
});
window.addEventListener("pageshow", (event) => {
  if (event.persisted) connect();
});
connect();
