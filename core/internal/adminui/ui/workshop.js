(() => {
  "use strict";
  const transfer = $("transfer");
  let busy = false;
  $("transfer-close").onclick = () => { if (!busy) transfer.close(); };
  transfer.addEventListener("cancel", e => { if (busy) e.preventDefault(); });

  async function stageRestore(body) {
    if (busy || state.importing || state.pendingPreviewId) return;
    document.activeElement?.blur();
    busy = state.importing = true;
    transfer.setAttribute("aria-busy", "true");
    info.textContent = t("Preparing your app…", "กำลังเตรียมแอป…");
    try {
      const preview = await api("/api/admin/restore", { method: "POST", body });
      transfer.close();
      showImportConsent(preview);
    } catch (err) {
      info.textContent = err.message === "wrong password or incomplete backup"
        ? t("Check your password and make sure the backup is complete.", "ตรวจรหัสผ่านและความสมบูรณ์ของไฟล์สำรองอีกครั้ง")
        : t("Could not prepare the app. ", "เตรียมแอปไม่สำเร็จ · ") + err.message;
    } finally {
      busy = state.importing = false;
      transfer.removeAttribute("aria-busy");
      renderSitesView();
    }
  }

  const mode = $("transfer-kind"), site = $("transfer-site"), file = $("transfer-file"),
    password = $("transfer-password"), check = $("transfer-check"), info = $("transfer-status"), go = $("transfer-go");
  function transferControls() {
    const restore = mode.dataset.kind === "restore", app = mode.dataset.kind === "app";
    for (const action of mode.children) {
      action.setAttribute("aria-pressed", String(action.dataset.action === mode.dataset.kind));
      action.disabled = action.dataset.action !== "restore" && !site.value;
    }
    reveal(false);
    $("transfer-password").placeholder = restore ? "" : t("At least 8 characters","อย่างน้อย 8 ตัวอักษร");
    $("backup-filename").textContent = "";
    $("transfer-summary").textContent = app ? t("Mini App only · .hnapp","เฉพาะ Mini App · .hnapp")
      : restore ? t("Restore app and history · .hnbak","กู้แอปพร้อมประวัติ · .hnbak")
      : t("Encrypted app and data · .hnbak","แอปพร้อมข้อมูลเข้ารหัส · .hnbak");
    transfer.querySelector(".guide-body").scrollTop = 0;
    $("transfer-source").classList.toggle("hidden",restore);
    $("transfer-upload").classList.toggle("hidden",!restore);
    $("transfer-pass").classList.toggle("hidden",app);
    $("transfer-confirm").classList.toggle("hidden",restore || app);
    file.required = restore;
    password.required = !app;
    check.required = !app && !restore;
    password.value = check.value = file.value = "";
    go.disabled = !restore && !site.value;
    go.textContent = restore ? t("Unlock & review","เปิดไฟล์และตรวจสอบ") : app ? t("Save app","บันทึกแอป") : t("Save backup","บันทึกไฟล์สำรอง");
    $("transfer-note").textContent = app
      ? t("Save the file and share it with your community. Recipients choose Import. Check web files and settings for private content. Database records stay on your device.",
          "บันทึกไฟล์แล้วส่งต่อให้ชุมชน ผู้รับกด “นำเข้า” เพื่อติดตั้ง ตรวจเนื้อหาหน้าเว็บและการตั้งค่าก่อนแชร์ ไฟล์นี้ไม่รวมข้อมูลจากฐานข้อมูล")
      : restore ? t("Select a trusted HostNow backup. If its ID is already installed, a separate copy will be created.",
          "เลือกไฟล์สำรอง HostNow ที่เชื่อถือได้ หากมี ID ซ้ำ จะกู้เป็นสำเนาโดยเก็บแอปเดิมไว้")
      : t("Includes all stored records, settings and history. Keep the password separately. A forgotten password cannot be recovered.",
          "รวมแอป ข้อมูลทุกรอบ และการตั้งค่า เก็บรหัสผ่านแยกจากไฟล์ หากลืมจะกู้รหัสไม่ได้");
    info.textContent = "";
  }
  function openTransfer(kind) {
    const ready = state.sites.filter(s => s.status === "ready");
    site.replaceChildren(...ready.map(s => new Option(siteDisplayName(s) + " · " + s.site_id,s.site_id)));
    if (ready.some(s => s.site_id === state.selectedSiteId)) site.value = state.selectedSiteId;
    $("transfer-auto").hidden = !ready.length;
    mode.dataset.kind = ready.length ? kind : "restore";
    transferControls();
    transfer.showModal();
  }
  $("transfer-open").onclick = () => openTransfer("backup");
  $("share-app").onclick = () => openTransfer("app");
  function reveal(on) {
    password.type = check.type = on ? "text" : "password";
    $("show-password").setAttribute("aria-pressed", String(on));
    $("show-password").innerHTML = art.icon(on ? "hide" : "eye");
  }
  $("show-password").onclick = () => reveal(password.type === "password");
  for (const b of mode.children) b.onclick = () => {
    if (busy || b.dataset.action === mode.dataset.kind) return;
    mode.dataset.kind = b.dataset.action;
    transferControls();
  };
  file.onchange = () => { $("backup-filename").textContent = file.files[0]?.name || ""; };
  const showResult = () => info.scrollIntoView({block:"nearest"});
  const observe = new MutationObserver(() => { if (transfer.open && info.textContent) showResult(); });
  observe.observe(info, { childList:true });
  transfer.addEventListener("close", () => { password.value = check.value = file.value = ""; });
  $("transfer-form").onsubmit = async e => {
    e.preventDefault();
    if (busy || !state.connected) return;
    reveal(false);
    document.activeElement?.blur();
    if (mode.dataset.kind !== "app" && [...password.value].length < 8) {
      info.textContent = t("Use at least 8 characters.","ตั้งรหัสผ่านอย่างน้อย 8 ตัวอักษร"); return;
    }
    if (mode.dataset.kind === "restore") {
      if (!file.files.length) return;
      const body = new FormData();
      body.append("password",password.value);
      body.append("backup",file.files[0]);
      await stageRestore(body);
      return;
    }
    if (mode.dataset.kind === "backup" && password.value !== check.value) {
      info.textContent = t("Passwords do not match.","รหัสผ่านทั้งสองช่องไม่ตรงกัน"); return;
    }
    transfer.setAttribute("aria-busy","true");
    go.disabled = busy = true;
    info.textContent = t("Preparing the file…","กำลังเตรียมไฟล์…");
    try {
      const data = await api("/api/admin/transfer/" + encodeURIComponent(site.value), {
        method:"POST",json:{kind:mode.dataset.kind,password:password.value}
      });
      const path = "/api/admin/download/" + data.ticket;
      password.value = check.value = "";
      if (ANDROID_HOST) {
        window.location.assign(path + "?name=" + encodeURIComponent(data.filename));
        info.textContent = t("Choose where to save the file.", "เลือกที่เก็บไฟล์และกดบันทึก");
      } else {
        const res = await adminFetch(path);
        if (!res.ok) throw Error("HTTP " + res.status);
        const url = URL.createObjectURL(await res.blob());
        const link = document.createElement("a");
        link.href = url;
        link.download = data.filename;
        document.body.append(link);
        link.click();
        link.remove();
        setTimeout(() => URL.revokeObjectURL(url), 30000);
        info.textContent = t("Download started · ","เริ่มดาวน์โหลด · ") + data.filename;
      }
    } catch (err) {
      info.textContent = t("Could not save. ","บันทึกไม่ได้ · ") + err.message;
    } finally {
      transfer.removeAttribute("aria-busy");
      go.disabled = busy = false;
    }
  };
})();
