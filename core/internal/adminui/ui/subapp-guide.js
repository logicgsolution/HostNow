(() => {
  "use strict";
  const dialog = $("subapp-guide-dialog"), body = $("guide-scroll");
  const status = $("subapp-guide-status"), fallback = $("subapp-guide-copy-field");
  const copyPrompt = $("subapp-guide-copy-prompt"), copyManifest = $("subapp-guide-copy-manifest");
  const languages = dialog.querySelectorAll("[data-guide-lang]");
  const cache = new Map(), drafts = [];
  let language, guide, request = 0, reading = false;
  const tr = (en, th) => language === "th" ? th : en;
  function report(message, ok = false) {
    status.toggleAttribute("data-success", ok);
    status.textContent = message;
  }
  function ready() {
    fallback.hidden = true;
    report(tr("Your notes stay on this page. Paste the prompt into your preferred AI.",
      "โจทย์อยู่ในหน้านี้เท่านั้น คัดลอกไปวางใน AI ที่คุณเลือกได้เลย"));
  }
  function promptText() {
    const lines = guide.fields.map(({label,hint},i) => "- " + label + " — " + (drafts[i]?.trim() || "[" + hint + "]"));
    return guide.prompt.replace(guide.brief, () => lines.join("\n"));
  }
  function showSection(reference) {
    reading = reference;
    $("guide-write").setAttribute("aria-pressed",String(!reference));
    $("guide-read").setAttribute("aria-pressed",String(reference));
    $("guide-compose").hidden = reference;
    $("guide-reference").hidden = !reference;
    body.scrollTop = 0;
    ready();
  }
  const example=$("guide-example");
  function updateExample(){
    example.hidden=drafts.some(value=>value?.trim());
    example.textContent=tr("Fill in a sample event survey","ลองใส่โจทย์ตัวอย่างแบบประเมินงาน");
  }
  example.onclick=()=>{
    if(!guide || drafts.some(value=>value?.trim())) return;
    drafts.splice(0,drafts.length,
      tr("Event feedback for workshop participants","แบบประเมินสำหรับผู้เข้าร่วมเวิร์กช็อป"),
      tr("Guests give 1–5 stars and an optional comment. Show confirmation after saving.","ให้ผู้ร่วมงานให้คะแนน 1–5 ดาว เขียนความเห็นได้ และแสดงผลยืนยันเมื่อบันทึกสำเร็จ"),
      tr("Only the host may read and export responses. Collect no names.","เฉพาะเจ้าของงานดูและส่งออกคำตอบได้ ไม่เก็บชื่อ"),
      tr("Mobile first, Thai and English, with large tap targets.","รองรับมือถือ ภาษาไทยและอังกฤษ ปุ่มกดง่าย"));
    render();
    document.querySelector("#guide-fields textarea")?.focus();
  };
  function render() {
    updateExample();
    $("guide-start").textContent = tr("Describe the app you need","อยากได้แอปแบบไหน");
    $("guide-intro").textContent = tr("Fill in any fields now or leave them blank for a reusable template. The prompt includes HostNow’s file layout, permissions and an example manifest.",
      "กรอกเฉพาะที่ต้องการ หรือเว้นว่างเพื่อคัดลอกแม่แบบ พรอมป์ต์จะรวมโครงสร้างไฟล์ สิทธิ์ และตัวอย่าง manifest.json ให้ด้วย");
    $("guide-fields").replaceChildren(...guide.fields.map(({label,hint},i) => {
      const row = document.createElement("label"), input = document.createElement("textarea");
      row.textContent = label;
      input.rows = i === 0 ? 1 : i === 1 ? 3 : 2;
      input.placeholder = hint;
      input.value = drafts[i] || "";
      input.addEventListener("input", () => {
        drafts[i] = input.value;
        updateExample();
        $("guide-output").textContent = promptText();
        ready();
      });
      row.append(input);
      return row;
    }));
    $("guide-view").textContent = tr("Preview full prompt","ดูพรอมป์ต์ฉบับเต็ม");
    $("guide-output").textContent = promptText();
    $("guide-steps-title").textContent = tr("From idea to installation","จากไอเดียถึงการติดตั้ง");
    const steps = [
      tr("Copy the AI prompt or write the app yourself. Keep private data and credentials out of your request.",
        "คัดลอกพรอมป์ต์ให้ AI หรือเขียนแอปเอง อย่าใส่รหัสผ่านหรือข้อมูลส่วนตัวในโจทย์"),
      tr("Save the complete files in the paths shown below. If you receive only code, save each file separately, then ZIP manifest.json and public/ together. Include admin/ only if needed.",
        "ถ้าได้คำตอบเป็นโค้ด ให้บันทึกแยกตามชื่อไฟล์ด้านล่าง แล้วบีบ manifest.json กับ public/ เป็น ZIP เดียวกัน เพิ่ม admin/ เฉพาะเมื่อมีหน้าควบคุม"),
      tr("Review the code, then choose Import in HostNow. Check the ID and permissions, approve, start hosting and test with Open as Guest.",
        "ตรวจโค้ดแล้วกด นำเข้า ใน HostNow ตรวจ ID และสิทธิ์ก่อนอนุมัติ จากนั้นกด เปิดโฮสต์ แล้วลอง เปิดแบบคนทั่วไป")
    ];
    $("guide-steps").replaceChildren(...steps.map(text => {
      const li = document.createElement("li"); li.textContent = text; return li;
    }));
    $("guide-structure").textContent = tr("Package layout","โครงสร้างไฟล์");
    $("guide-json").textContent = tr("Survey example","ตัวอย่างแบบสอบถาม");
    $("subapp-guide-tree").textContent = guide.package_tree;
    $("subapp-guide-manifest").textContent = guide.manifest;
    const sections = [{title:tr("SDK quick reference","การเรียกใช้ SDK"),items:guide.rules},...guide.sections];
    $("subapp-guide-sections").replaceChildren(...sections.map(({title,items}) => {
      const details = document.createElement("details"), heading = document.createElement("summary");
      const list = document.createElement("ul");
      heading.textContent = title;
      for (const item of items) {
        const row = document.createElement("li");
        row.textContent = item;
        list.append(row);
      }
      details.append(heading,list);
      return details;
    }));
    $("subapp-guide-content").hidden = false;
    copyPrompt.disabled = copyManifest.disabled = false;
    showSection(reading);
  }

  async function load(lang) {
    const current = ++request;
    language = dialog.lang = lang;
    guide = null;
    for (const b of languages) b.setAttribute("aria-pressed",String(b.dataset.guideLang === lang));
    $("subapp-guide-title").textContent = tr("Mini App Guide","คู่มือ Mini App");
    $("subapp-guide-close").setAttribute("aria-label",tr("Close","ปิด"));
    $("guide-write").textContent = tr("AI prompt","พรอมป์ต์ AI");
    $("guide-read").textContent = tr("Files & API","โครงสร้างและ API");
    copyPrompt.querySelector("span").textContent = tr("Copy prompt","คัดลอกพรอมป์ต์");
    copyManifest.textContent = tr("Copy JSON","คัดลอก JSON");
    fallback.setAttribute("aria-label",tr("Text to copy","ข้อความสำหรับคัดลอก"));
    fallback.hidden = $("subapp-guide-content").hidden = true;
    copyPrompt.disabled = copyManifest.disabled = true;
    report(tr("Loading guide…","กำลังโหลดคู่มือ…"));
    try {
      if (!cache.has(lang)) cache.set(lang,await api("/api/admin/mini-app-guide?lang="+lang));
      if (current !== request || !dialog.open) return;
      guide = cache.get(lang);
      render();
    } catch {
      if (current === request) report(tr("Select a language to retry.","เลือกภาษาอีกครั้งเพื่อลองใหม่"));
    }
  }
  async function copy(text, success, button) {
    const current = request;
    fallback.hidden = true;
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      if (current !== request || !dialog.open) return;
      fallback.value = text;
      fallback.hidden = false;
      body.scrollTop = 0;
      fallback.focus();
      fallback.select();
      let copied = false;
      try { copied = document.execCommand("copy"); } catch {}
      if (!copied) {
        report(tr("Select Copy in the browser menu.","เลือกเมนูคัดลอกของเบราว์เซอร์"));
        return;
      }
      fallback.hidden = true;
      button.focus();
    }
    if (current === request) report(success,true);
  }
  $("subapp-guide-open").onclick = () => {
    reading = false;
    $("guide-preview").open = false;
    dialog.showModal();
    void load(uiLanguage);
  };
  $("subapp-guide-close").onclick = () => dialog.close();
  dialog.onclose = () => { request++; fallback.value = ""; };
  for (const b of languages) b.onclick = () => load(b.dataset.guideLang);
  $("guide-write").onclick = () => { if (guide) showSection(false); };
  $("guide-read").onclick = () => { if (guide) showSection(true); };
  copyPrompt.onclick = () => copy(promptText(),tr("Prompt copied. Paste it into your AI chat.","คัดลอกแล้ว วางในแชท AI ได้เลย"),copyPrompt);
  copyManifest.onclick = () => copy(guide.manifest,tr("manifest.json copied.","คัดลอก manifest.json แล้ว"),copyManifest);
})();
