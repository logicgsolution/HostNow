(() => {
  const dialog = $("site-config-dialog");
  const current = $("site-config-current");
  const status = $("site-config-status");
  const input = $("site-config-json");
  const checkButton = $("site-config-preview");
  const closeButton = $("site-config-close");
  let siteID;
  let revision;
  let loading;
  let checking = false;

  const configPath = () => `/api/admin/sites/${encodeURIComponent(siteID)}/config`;

  function renderControls() {
    input.disabled = !revision || checking;
    checkButton.disabled = !revision || checking;
    closeButton.disabled = checking;
  }

  $("site-config-btn").addEventListener("click", async () => {
    if (dialog.open || !state.connected || state.importing || state.pendingPreviewId) return;
    const site = state.sites.find((item) => item.site_id === state.selectedSiteId);
    if (site?.status !== "ready") return;
    siteID = site.site_id;
    revision = null;
    input.value = "";
    current.open = false;
    current.classList.add("hidden");
    $("site-config-title").textContent = `${t("SubApp Settings", "ตั้งค่า SubApp")} · ${siteDisplayName(site)}`;
    status.textContent = t("Loading settings…", "กำลังอ่านการตั้งค่า…");
    renderControls();
    dialog.showModal();
    const request = new AbortController();
    loading = request;
    try {
      const data = await api(configPath(), { signal: request.signal });
      if (loading !== request || !dialog.open) return;
      input.value = JSON.stringify(data.manifest, null, 2);
      $("site-config-summary").innerHTML = renderConsentPolicies(data.manifest, data.game_master);
      current.classList.remove("hidden");
      revision = data.revision;
      status.textContent = t("Review the changes before saving.", "ตรวจค่าก่อนบันทึกและยืนยันในหน้าถัดไป");
    } catch (error) {
      if (loading === request) status.textContent = t(`Could not load settings. ${error.message}`, `อ่านการตั้งค่าไม่สำเร็จ · ${error.message}`);
    } finally {
      if (loading === request) {
        loading = null;
        renderControls();
      }
    }
  });

  $("site-config-form").addEventListener("submit", async (event) => {
    event.preventDefault();
    if (!revision || checking || state.importing || state.pendingPreviewId) return;
    checking = true;
    renderControls();
    status.textContent = t("Checking manifest.json…", "กำลังตรวจสอบ manifest.json…");
    try {
      const prev = await api(`${configPath()}/preview`, {
        method: "POST",
        headers: { "Content-Type": "application/json", "If-Match": revision },
        body: input.value,
      });
      dialog.close();
      showImportConsent(prev);
      $("import-btn").disabled = true;
      $("site-config-btn").disabled = true;
    } catch (error) {
      status.textContent = t(`Could not review changes. ${error.message}`, `ตรวจการเปลี่ยนแปลงไม่สำเร็จ · ${error.message}`);
    } finally {
      checking = false;
      renderControls();
    }
  });

  closeButton.addEventListener("click", () => dialog.close());
  dialog.addEventListener("cancel", (event) => { if (checking) event.preventDefault(); });
  dialog.addEventListener("close", () => {
    loading?.abort();
    loading = null;
  });
})();
