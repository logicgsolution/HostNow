(() => {
  const dialog = $("site-config-dialog");
  const current = $("site-config-current");
  const status = $("site-config-status");
  const input = $("site-config-json");
  const checkButton = $("site-config-preview");
  const closeButton = $("site-config-close");
  const tabForm = $("cfg-tab-form");
  const tabJson = $("cfg-tab-json");
  const formFields = $("cfg-form-fields");
  const jsonWrap = $("cfg-json-wrap");

  const fName = $("cfg-name");
  const fVersion = $("cfg-version");
  const fMaxSessions = $("cfg-max-sessions");
  const fMaxDB = $("cfg-max-db");
  const fRateLimit = $("cfg-rate-limit");
  const fRealtime = $("cfg-realtime");
  const formInputs = [fName, fVersion, fMaxSessions, fMaxDB, fRateLimit, fRealtime];

  let siteID;
  let revision;
  let loading;
  let checking = false;
  let mode = "form";

  const configPath = () => `/api/admin/sites/${encodeURIComponent(siteID)}/config`;

  function setMode(next) {
    if (next === "form") {
      try {
        populateForm(JSON.parse(input.value || "{}"));
      } catch {
        status.textContent = t("Fix invalid JSON before switching to Form mode.", "กรุณาแก้รูปแบบ JSON ให้ถูกต้องก่อนสลับกลับโหมดฟอร์ม");
        return;
      }
    }
    mode = next;
    tabForm.classList.toggle("active", mode === "form");
    tabJson.classList.toggle("active", mode === "json");
    formFields.classList.toggle("hidden", mode !== "form");
    jsonWrap.classList.toggle("hidden", mode !== "json");
  }

  function populateForm(m) {
    fName.value = m.name || "";
    fVersion.value = m.version || "1.0.0";
    fMaxSessions.value = String(m.limits?.max_sessions ?? 100);
    fMaxDB.value = String(m.limits?.max_db_size_mb ?? 50);
    fRateLimit.value = String(m.limits?.rate_limit_per_sec ?? 10);
    fRealtime.checked = Boolean(m.realtime?.enabled);
  }

  function syncFormToJSON() {
    if (!input.value.trim()) return;
    try {
      const m = JSON.parse(input.value);
      m.name = fName.value.trim() || m.name;
      m.version = fVersion.value.trim() || m.version;
      m.limits = m.limits || {};
      const maxSess = parseInt(fMaxSessions.value, 10);
      if (maxSess > 0) m.limits.max_sessions = maxSess;
      const maxDB = parseInt(fMaxDB.value, 10);
      if (maxDB > 0) m.limits.max_db_size_mb = maxDB;
      const rate = parseInt(fRateLimit.value, 10);
      if (rate > 0) m.limits.rate_limit_per_sec = rate;
      if (fRealtime.checked) {
        m.realtime = m.realtime || {};
        m.realtime.enabled = true;
      } else if (m.realtime) {
        m.realtime.enabled = false;
      }
      input.value = JSON.stringify(m, null, 2);
    } catch {}
  }

  for (const el of formInputs) {
    el.addEventListener("input", syncFormToJSON);
    el.addEventListener("change", syncFormToJSON);
  }
  tabForm.addEventListener("click", () => setMode("form"));
  tabJson.addEventListener("click", () => setMode("json"));

  function renderControls() {
    const disabled = !revision || checking;
    input.disabled = disabled;
    for (const el of formInputs) el.disabled = disabled;
    checkButton.disabled = disabled;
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
    mode = "form";
    tabForm.classList.add("active");
    tabJson.classList.remove("active");
    formFields.classList.remove("hidden");
    jsonWrap.classList.add("hidden");
    $("site-config-title").textContent = `${t("Mini App Settings", "ตั้งค่า Mini App")} · ${siteDisplayName(site)}`;
    status.textContent = t("Loading settings…", "กำลังอ่านการตั้งค่า…");
    renderControls();
    dialog.showModal();
    const request = new AbortController();
    loading = request;
    try {
      const data = await api(configPath(), { signal: request.signal });
      if (loading !== request || !dialog.open) return;
      input.value = JSON.stringify(data.manifest, null, 2);
      populateForm(data.manifest);
      $("site-config-summary").innerHTML = renderConsentPolicies(data.manifest, data.game_master);
      current.classList.remove("hidden");
      revision = data.revision;
      status.textContent = t("Edit fields or switch to Advanced JSON, then click Review & Save.", "แก้ไขค่าที่ต้องการหรือสลับไป JSON ขั้นสูง แล้วกดตรวจสอบและบันทึก");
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
    if (mode === "form") syncFormToJSON();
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
