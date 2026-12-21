(() => {
  const dialog = $("store-dialog");
  const collectionSelect = $("store-collection");
  const runSelect = $("store-run");
  const editor = $("store-editor");
  const value = $("store-value");
  const status = $("store-status");
  let siteID;
  let collections = [];
  let nextCursor = 0;
  let selectedRecord;
  let latestRunID;
  let loading;
  let writing = false;
  let lastWrite;

  const root = () => `/api/admin/data/${encodeURIComponent(siteID)}`;
  const collection = () => collections.find((item) => item.name === collectionSelect.value);
  const path = () => `${root()}/${encodeURIComponent(collectionSelect.value)}`;
  const frozen = () => !!state.active?.frozen && state.active.site_id === siteID;
  const editable = () => {
    const item = collection();
    return item && !item.archived && !["append_only", "submission", "ticket"].includes(item.scope);
  };

  function renderControls() {
    const item = collection();
    const isFrozen = frozen();
    const writeBlocked = writing || !!loading || isFrozen;
    $("store-freeze-note").classList.toggle("hidden", !isFrozen);
    for (const id of ["store-csv", "store-json"]) {
      $(id).disabled = writing || !!loading || !item?.exportable;
    }
    $("store-clear").disabled = writing || !!loading || !item;
    $("store-reload").disabled = writing || !!loading || !item;
    $("store-next").classList.toggle("hidden", nextCursor === 0);
    $("store-next").disabled = writing || !!loading;
    collectionSelect.disabled = writing;
    runSelect.disabled = writing;
    editor.classList.toggle("hidden", !editable());
    for (const id of ["store-save", "store-new", "store-delete", "store-value"]) {
      $(id).disabled = writeBlocked;
    }
    for (const button of $("store-rows").querySelectorAll(".store-record-edit")) {
      button.disabled = writeBlocked;
    }
    $("store-delete").classList.toggle("hidden", !selectedRecord);
  }

  function selectRecord(record) {
    selectedRecord = record?.record_id;
    value.value = record ? JSON.stringify(record.data, null, 2) : "{}";
    renderControls();
  }

  function showPage(records) {
    const rows = records.map((record) => {
      const row = document.createElement("li");
      const label = document.createElement("small");
      label.textContent = `${new Date(record.created_at).toLocaleString(t("en-US", "th-TH"))} · ${record.run_id}`;
      const body = document.createElement("pre");
      body.textContent = JSON.stringify(record.data, null, 2);
      const pairs = record.data && typeof record.data === "object" && !Array.isArray(record.data)
        ? Object.entries(record.data) : [];
      if (pairs.length && pairs.length <= 40 && pairs.every(([,v]) => v === null || typeof v !== "object")) {
        const answers = document.createElement("dl");
        for (const [key,v] of pairs) {
          const term = document.createElement("dt");
          term.textContent = key;
          const content = document.createElement("dd");
          content.textContent = v == null ? "—" : String(v);
          answers.append(term,content);
        }
        const raw = document.createElement("details");
        const caption = document.createElement("summary");
        caption.textContent = t("Show JSON","ดู JSON");
        raw.append(caption,body);
        row.append(label,answers,raw);
      } else {
        row.append(label,body);
      }
      if (editable()) {
        const edit = document.createElement("button");
        edit.type = "button";
        edit.className = "text-btn store-record-edit";
        edit.textContent = t("Edit Record", "แก้ไขรายการนี้");
        edit.addEventListener("click", () => {
          if (!edit.disabled) {
            selectRecord(record);
            value.focus();
          }
        });
        row.append(edit);
      }
      return row;
    });
    $("store-rows").replaceChildren(...rows);
  }

  async function loadPage(cursor = 0) {
    loading?.abort();
    const request = new AbortController();
    loading = request;
    nextCursor = 0;
    selectRecord();
    showPage([]);
    if (!collection()) {
      loading = null;
      status.textContent = t("This site has no collections yet.", "ไซต์นี้ยังไม่มีชุดข้อมูล");
      renderControls();
      return;
    }
    status.textContent = t("Loading records…", "กำลังอ่านข้อมูล…");
    const query = new URLSearchParams({ run: runSelect.value, cursor, limit: 20 });
    try {
      const data = await api(`${path()}?${query}`, { signal: request.signal });
      if (loading !== request || !dialog.open) return;
      if (runSelect.value === "latest") latestRunID = data.run_id;
      nextCursor = data.next_cursor || 0;
      showPage(data.records);
      const count = data.records.length;
      status.textContent = count ? t(`${count} ${count === 1 ? "record" : "records"} on this page`, `${count} รายการในหน้านี้`) :
        t("No records in the selected run.", "ยังไม่มีข้อมูลในรอบที่เลือก");
    } catch (error) {
      if (loading === request) status.textContent = t(`Could not load records. ${error.message}`, `อ่านข้อมูลไม่สำเร็จ · ${error.message}`);
    } finally {
      if (loading === request) {
        loading = null;
        renderControls();
      }
    }
  }

  async function openPanel(site, preferred) {
    if (!site?.has_store || !state.connected || dialog.open) return;
    $("store-clear").classList.toggle("hidden", !!preferred);
    siteID = site.site_id;
    collections = [];
    collectionSelect.replaceChildren();
    runSelect.value = "latest";
    status.textContent = t("Loading collections…", "กำลังอ่านชุดข้อมูล…");
    $("store-title").textContent = `${t("Data", "ข้อมูล")} · ${siteDisplayName(site)}`;
    showPage([]);
    selectRecord();
    dialog.showModal();
    const request = new AbortController();
    loading = request;
    renderControls();
    try {
      const result = await api(root(), { signal: request.signal });
      if (loading !== request || !dialog.open) return;
      collections = result.collections;
      latestRunID = result.latest_run_id;
      collectionSelect.replaceChildren(...collections.map((item) =>
        new Option(item.archived ? `${item.name} ${t("(archived)", "(เก็บถาวร)")}` : item.name, item.name)));
      if (preferred && collections.some((c) => c.name === preferred && c.exportable)) {
        collectionSelect.value = preferred;
        runSelect.value = "all";
      }
      await loadPage();
    } catch (error) {
      if (loading === request) status.textContent = t(`Could not load collections. ${error.message}`, `อ่านชุดข้อมูลไม่สำเร็จ · ${error.message}`);
    } finally {
      if (loading === request) {
        loading = null;
        renderControls();
      }
    }
  }

  async function mutate(method, resource, json) {
    if (writing || loading || frozen() || !editable()) return;
    const signature = JSON.stringify([method, resource, json]);
    if (lastWrite?.signature !== signature) {
      lastWrite = { signature, key: crypto.randomUUID() };
    }
    writing = true;
    renderControls();
    try {
      await api(resource, { method, json, headers: { "X-HostNow-Idempotency-Key": lastWrite.key } });
      lastWrite = null;
      await loadPage();
      showToast(method === "DELETE" ? t("Record deleted.", "ลบรายการแล้ว") : t("Record saved.", "บันทึกข้อมูลแล้ว"));
    } catch (error) {
      status.textContent = t(`Could not change the record. ${error.message}`, `แก้ไขข้อมูลรายการไม่สำเร็จ · ${error.message}`);
    } finally {
      writing = false;
      renderControls();
    }
  }

  async function download(format) {
    if (!collection()?.exportable || writing || loading) return;
    const name = `${siteID}-${collectionSelect.value.replace(/[^\w-]+/g, "_")}.${format}`;
    const query = new URLSearchParams({ run: runSelect.value, format });
    if (ANDROID_HOST) {
      window.location.assign(`${path()}/export?${query}`);
      return;
    }
    writing = true;
    renderControls();
    status.textContent = t("Preparing the file…", "กำลังเตรียมไฟล์…");
    try {
      const response = await adminFetch(`${path()}/export?${query}`);
      if (!response.ok) throw new Error((await response.json().catch(() => ({}))).error || `HTTP ${response.status}`);
      const url = URL.createObjectURL(await response.blob());
      const link = document.createElement("a");
      link.href = url;
      link.download = name;
      document.body.append(link);
      link.click();
      link.remove();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
      status.textContent = t(`Created ${name}.`, `สร้างไฟล์ ${name} แล้ว`);
    } catch (error) {
      status.textContent = t(`Could not export the file. ${error.message}`, `ส่งออกไฟล์ไม่สำเร็จ · ${error.message}`);
    } finally {
      writing = false;
      renderControls();
    }
  }

  // A GM can only request the trusted panel. The host chooses whether to save.
  window.addEventListener("message", (event) => {
    const frame = $("gm-frame");
    if (!ANDROID_HOST || event.source !== frame.contentWindow || !state.active ||
        frame.dataset.run !== state.active.run_id || $("gm-view").classList.contains("hidden") ||
        event.origin !== new URL(frame.src).origin || event.data?.type !== "hostnow:open-export") return;
    const site = state.sites.find((s) => s.site_id === state.active.site_id);
    if (state.active.game_master?.collections?.[event.data.collection]?.read) {
      void openPanel(site, event.data.collection);
    }
  });

  $("site-data-btn").addEventListener("click", () => openPanel(state.sites.find((site) => site.site_id === state.selectedSiteId)));
  $("live-data-btn").addEventListener("click", () => {
    $("details-sheet").classList.add("hidden");
    openPanel(state.sites.find((site) => site.site_id === state.active?.site_id));
  });
  $("store-close").addEventListener("click", () => { if (!writing) dialog.close(); });
  document.addEventListener("hostnow:statechange", () => { if (dialog.open) renderControls(); });
  dialog.addEventListener("cancel", (event) => { if (writing) event.preventDefault(); });
  dialog.addEventListener("close", () => {
    loading?.abort();
    loading = null;
  });
  collectionSelect.addEventListener("change", () => loadPage());
  runSelect.addEventListener("change", () => loadPage());
  $("store-reload").addEventListener("click", () => loadPage());
  $("store-next").addEventListener("click", () => loadPage(nextCursor));
  $("store-new").addEventListener("click", () => selectRecord());
  $("store-delete").addEventListener("click", () => {
    if (selectedRecord && confirm(t("Delete the selected record?", "ลบข้อมูลรายการที่เลือกหรือไม่?"))) {
      mutate("DELETE", `${path()}/${encodeURIComponent(selectedRecord)}`);
    }
  });
  editor.addEventListener("submit", (event) => {
    event.preventDefault();
    if (!editable() || frozen()) return;
    try {
      const data = JSON.parse(value.value);
      if (!data || typeof data !== "object" || Array.isArray(data)) throw new Error();
      const recordPath = selectedRecord ? `${path()}/${encodeURIComponent(selectedRecord)}` : path();
      mutate(selectedRecord ? "PUT" : "POST", recordPath, data);
    } catch {
      status.textContent = t("Enter a JSON object.", "กรอกข้อมูลเป็น JSON object");
    }
  });
  $("store-csv").addEventListener("click", () => download("csv"));
  $("store-json").addEventListener("click", () => download("json"));
  $("store-clear").addEventListener("click", async () => {
    if (!collection() || writing || loading) return;
    const scope = runSelect.value;
    const round = scope === "latest" ? t(`the latest run (${latestRunID})`, `รอบล่าสุด (${latestRunID})`) : t("all runs", "ทุกรอบ");
    if (!confirm(t(`Clear data from “${collectionSelect.value}” for ${round}?`, `ล้างข้อมูล «${collectionSelect.value}» ใน${round}หรือไม่?`))) return;
    writing = true;
    renderControls();
    try {
      const query = new URLSearchParams({ run: scope, expected_run_id: scope === "latest" ? latestRunID : "" });
      const result = await api(`${path()}/clear?${query}`, { method: "POST" });
      await loadPage();
      const deleted = result.deleted;
      const cleared = t(`Cleared ${deleted} ${deleted === 1 ? "record" : "records"}.`, `ล้างข้อมูล ${deleted} รายการแล้ว`);
      status.textContent = cleared + (result.quota_still_exceeded ? t(" The storage limit is still exceeded.", " พื้นที่ยังเกินโควต้า") : "");
    } catch (error) {
      status.textContent = t(`Could not clear the data. ${error.message}`, `ล้างข้อมูลไม่สำเร็จ · ${error.message}`);
    } finally {
      writing = false;
      renderControls();
    }
  });
})();
