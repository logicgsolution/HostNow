(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s || "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  let activePollId = "poll-default-1";

  async function refreshVotes() {
    try {
      const page = await window.HostNow.store.get("votes", { limit: 50 });
      const counts = {};
      for (const r of page.records || []) {
        if (r.data?.poll_id !== activePollId) continue;
        const c = r.data.choice || "Other";
        counts[c] = (counts[c] || 0) + 1;
      }
      const entries = Object.entries(counts);
      $("tally-box").innerHTML = entries.length
        ? entries.map(([k, v]) => `<li><strong>${esc(k)}</strong> — ${v} vote(s)</li>`).join("")
        : `<li><small>No votes yet for ${esc(activePollId)}.</small></li>`;
    } catch {}
  }

  async function refreshGuestbook() {
    try {
      const page = await window.HostNow.store.get("guestbook", { limit: 30 });
      const items = (page.records || []).slice().reverse();
      $("adm-gb-list").innerHTML = items.length
        ? items.map((r) => `<li><strong>${esc(r.data.name)}</strong>: ${esc(r.data.message)}</li>`).join("")
        : `<li><small>No guestbook messages yet.</small></li>`;
    } catch {}
  }

  $("announce-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const text = $("announce-text").value.trim();
    if (!text) return;
    try {
      await window.HostNow.store.set("announcements", { text, poll_id: activePollId });
      window.HostNow.rt.emit("announcement", { text });
      $("announce-text").value = "";
      $("adm-status").textContent = "Announcement broadcasted to all guests!";
    } catch (err) {
      $("adm-status").textContent = err.message;
    }
  });

  $("poll-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const question = $("poll-q").value.trim();
    if (!question) return;
    activePollId = "poll-" + Date.now();
    try {
      await window.HostNow.store.set("announcements", { text: `New Poll: ${question}`, poll_id: activePollId, poll_question: question });
      window.HostNow.rt.emit("poll_updated", { poll_id: activePollId, question });
      $("poll-q").value = "";
      $("adm-status").textContent = `Started new poll (${activePollId})!`;
      await refreshVotes();
    } catch (err) {
      $("adm-status").textContent = err.message;
    }
  });

  window.HostNow.rt.onStatus((s) => { $("adm-ws").textContent = s; });
  window.HostNow.rt.onPresence((p) => { $("adm-online").textContent = String(p.online ?? 0); });
  window.HostNow.rt.on("poll_voted", () => void refreshVotes());
  window.HostNow.rt.on("guestbook_posted", () => {
    window.HostNow.rt.emit("guestbook_refresh", {});
    void refreshGuestbook();
  });
  window.HostNow.rt.on("guest_ping", (payload, source) => {
    const sid = source?.sessionId || "";
    const li = document.createElement("li");
    li.innerHTML = `<strong>${esc(payload?.name || sid)}</strong> waved at ${esc(payload?.time || "")} ` +
      (sid ? `<button class="btn secondary" type="button" style="padding:0.25rem 0.6rem;font-size:0.75rem;margin-left:0.5rem;">Reply Privately</button>` : "");
    const btn = li.querySelector("button");
    if (btn && sid) {
      btn.addEventListener("click", () => {
        window.HostNow.rt.sendTo(sid, "direct_reply", { message: `Hello ${payload?.name || "Guest"}! Thanks for trying HostNow.` });
        btn.textContent = "Replied ✓";
        btn.disabled = true;
      });
    }
    const list = $("ping-list");
    if (list.firstElementChild?.querySelector("small")) list.innerHTML = "";
    list.prepend(li);
  });

  void refreshVotes();
  void refreshGuestbook();
})();
