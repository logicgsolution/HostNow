(() => {
  const $ = (id) => document.getElementById(id);
  let lang = "en";
  let currentPollId = "poll-default-1";
  let mySessionId = "";

  const t = (en, th) => (lang === "th" ? th : en);
  const esc = (s) => String(s || "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

  function applyLang() {
    document.querySelectorAll("[data-th]").forEach((el) => {
      if (!el.dataset.en) el.dataset.en = el.textContent;
      el.textContent = lang === "th" ? el.dataset.th : el.dataset.en;
    });
  }

  $("lang-btn").addEventListener("click", () => {
    lang = lang === "en" ? "th" : "en";
    applyLang();
  });

  async function loadAnnouncement() {
    try {
      const page = await window.HostNow.store.get("announcements", { limit: 1 });
      const latest = page.records?.[page.records.length - 1]?.data;
      if (latest?.text) $("announcement-box").textContent = latest.text;
      if (latest?.poll_id) currentPollId = latest.poll_id;
      if (latest?.poll_question) $("poll-question").textContent = latest.poll_question;
    } catch {}
  }

  async function loadGuestbook() {
    try {
      const page = await window.HostNow.store.get("guestbook", { limit: 30 });
      const items = (page.records || []).slice().reverse();
      $("gb-list").innerHTML = items.length
        ? items.map((r) => `<li><strong>${esc(r.data.name)}</strong>: ${esc(r.data.message)}<small>${esc(r.created_at || "")}</small></li>`).join("")
        : `<li><small>${t("No messages yet. Say hello!", "ยังไม่มีข้อความ ลองพิมพ์ทักทายดูเลย!")}</small></li>`;
    } catch (err) {
      $("gb-status").textContent = err.message;
    }
  }

  $("poll-options").addEventListener("click", async (e) => {
    const btn = e.target.closest("[data-choice]");
    if (!btn) return;
    const choice = btn.dataset.choice;
    $("poll-status").textContent = t("Submitting vote…", "กำลังส่งโหวต…");
    try {
      await window.HostNow.store.set("votes", { poll_id: currentPollId, choice });
      $("poll-status").textContent = t(`Voted for "${choice}"! (1 vote per poll enforced)`, `โหวต "${choice}" สำเร็จแล้ว! (ระบบล็อก 1 คน 1 สิทธิ์ต่อรอบ)`);
      window.HostNow.rt.emit("poll_voted", { poll_id: currentPollId, choice });
    } catch (err) {
      if (String(err.message).includes("409") || String(err.message).toLowerCase().includes("conflict")) {
        $("poll-status").textContent = t("You already voted in this poll (server-enforced 409 Conflict).", "คุณโหวตในรอบนี้ไปแล้ว (เซิร์ฟเวอร์ป้องกันโหวตซ้ำ 409 Conflict)");
      } else {
        $("poll-status").textContent = err.message;
      }
    }
  });

  $("gb-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const name = $("gb-name").value.trim();
    const message = $("gb-msg").value.trim();
    if (!name || !message) return;
    $("gb-status").textContent = t("Posting…", "กำลังส่ง…");
    try {
      await window.HostNow.store.set("guestbook", { name, message });
      $("gb-msg").value = "";
      $("gb-status").textContent = t("Posted!", "ส่งข้อความแล้ว!");
      window.HostNow.rt.emit("guestbook_posted", { name });
      await loadGuestbook();
    } catch (err) {
      $("gb-status").textContent = err.message;
    }
  });

  $("ping-btn").addEventListener("click", () => {
    const name = $("gb-name").value.trim() || mySessionId || "Guest";
    window.HostNow.rt.emit("guest_ping", { name, time: new Date().toLocaleTimeString() });
    $("ping-status").textContent = t("Wave sent to App Admin!", "ส่งสัญญาณทักทายไปที่หน้า App Admin แล้ว!");
  });

  window.HostNow.rt.onStatus((s) => {
    $("ws-status").textContent = s === "connected" ? t("Connected", "เชื่อมต่อแล้ว") : s;
  });
  window.HostNow.rt.onPresence((p) => {
    $("online-count").textContent = String(p.online ?? 1);
  });
  window.HostNow.rt.on("announcement", (payload) => {
    if (payload?.text) $("announcement-box").textContent = payload.text;
  });
  window.HostNow.rt.on("poll_updated", (payload) => {
    if (payload?.poll_id) currentPollId = payload.poll_id;
    if (payload?.question) $("poll-question").textContent = payload.question;
    $("poll-status").textContent = t("New poll started! You can vote now.", "เริ่มโพลรอบใหม่แล้ว! กดโหวตได้เลย");
  });
  window.HostNow.rt.on("guestbook_refresh", () => void loadGuestbook());
  window.HostNow.rt.on("direct_reply", (payload) => {
    const box = $("private-reply");
    box.textContent = `${t("Private reply from App Admin:", "ข้อความส่วนตัวจาก App Admin:")} ${payload?.message || ""}`;
    box.classList.remove("hidden");
  });

  fetch("/_hostnow/api/session").then((r) => r.json()).then((s) => { mySessionId = s.session_id || ""; }).catch(() => {});
  void loadAnnouncement();
  void loadGuestbook();
})();
