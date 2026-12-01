(() => {
  const dialog = $("subapp-guide-dialog");
  const status = $("subapp-guide-status");
  const copyField = $("subapp-guide-copy-field");
  const copyPrompt = $("subapp-guide-copy-prompt");
  const copyManifest = $("subapp-guide-copy-manifest");
  const readyMessage = () => t('Fill in "What to build" before using the prompt.', "เติมรายละเอียดแอปในหัวข้อ “สิ่งที่ต้องการสร้าง” ก่อนใช้พรอมป์");
  const guides = new Map();

  function renderGuide(data) {
    $("subapp-guide-tree").textContent = data.package_tree;
    $("subapp-guide-manifest").textContent = data.manifest;
    const sections = data.sections.map(({ title, items }) => {
      const section = document.createElement("section");
      const heading = document.createElement("h4");
      heading.textContent = title;
      const list = document.createElement("ul");
      for (const item of items) {
        const row = document.createElement("li");
        row.textContent = item;
        list.append(row);
      }
      section.append(heading, list);
      return section;
    });
    $("subapp-guide-sections").replaceChildren(...sections);
    $("subapp-guide-content").hidden = false;
    copyPrompt.disabled = false;
    copyManifest.disabled = false;
  }

  async function copyGuideText(text, successMessage, button) {
    copyField.hidden = true;
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      if (!dialog.open) return;
      copyField.value = text;
      copyField.hidden = false;
      copyField.focus();
      copyField.select();
      let copied = false;
      try {
        copied = document.execCommand("copy");
      } catch {}
      if (!copied) {
        status.textContent = t("The text is selected. Use your browser's Copy command.", "เลือกข้อความไว้แล้ว ใช้เมนูคัดลอกของเบราว์เซอร์");
        return;
      }
      copyField.hidden = true;
      button.focus();
    }
    status.textContent = successMessage;
  }

  $("subapp-guide-open").addEventListener("click", async () => {
    const language = uiLanguage;
    copyField.hidden = true;
    copyPrompt.disabled = true;
    copyManifest.disabled = true;
    $("subapp-guide-content").hidden = true;
    status.textContent = t("Loading the guide…", "กำลังโหลดคู่มือ…");
    dialog.showModal();
    try {
      let guide = guides.get(language);
      if (!guide) {
        guide = await api(`/api/admin/subapp-guide?lang=${language}`);
        guides.set(language, guide);
      }
      if (dialog.open && uiLanguage === language) {
        renderGuide(guide);
        status.textContent = readyMessage();
      }
    } catch {
      if (dialog.open && uiLanguage === language) {
        status.textContent = t("Could not load the guide. Close it and open it again.", "โหลดคู่มือไม่สำเร็จ ปิดหน้าต่างนี้แล้วกดเปิดอีกครั้ง");
      }
    }
  });

  $("subapp-guide-close").addEventListener("click", () => dialog.close());
  copyPrompt.addEventListener("click", () => copyGuideText(guides.get(uiLanguage).prompt, t("Prompt copied.", "คัดลอกพรอมป์แล้ว"), copyPrompt));
  copyManifest.addEventListener("click", () => copyGuideText(guides.get(uiLanguage).manifest, t("manifest.json copied.", "คัดลอก manifest.json แล้ว"), copyManifest));
})();
