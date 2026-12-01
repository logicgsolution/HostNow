(() => {
  const $ = (id) => document.getElementById(id);
  const picker = $("language");
  const urlLanguage = new URLSearchParams(location.search).get("lang");
  let savedLanguage;
  try { savedLanguage = localStorage.getItem("hostnow.party-quiz.language"); } catch {}
  let language = (urlLanguage ?? savedLanguage) === "th" ? "th" : "en";
  const labels = [...document.querySelectorAll("[data-th]")].map((el) => [el, el.textContent, el.dataset.th]);
  const englishTitle = document.title;
  let status = ["", ""];
  const t = (en, th) => language === "th" ? th : en;

  function renderLanguage() {
    document.documentElement.lang = language;
    document.title = t(englishTitle, "เกมตอบคำถาม");
    picker.value = language;
    picker.setAttribute("aria-label", t("Language", "ภาษา"));
    for (const [element, en, th] of labels) element.textContent = t(en, th);
    $("status").textContent = t(...status);
  }
  picker.addEventListener("change", () => {
    language = picker.value === "th" ? "th" : "en";
    try { localStorage.setItem("hostnow.party-quiz.language", language); } catch {}
    renderLanguage();
  });
  renderLanguage();

  function show(en, th) {
    status = [en, th];
    $("status").textContent = t(en, th);
  }
  function showError(error) {
    if (error.status === 423) show("The host paused new writes.", "ผู้จัดพักการบันทึกข้อมูลใหม่");
    else if (error.status === 403) show("This session cannot perform that action. Reopen the room.", "เซสชันนี้ทำรายการไม่ได้ กรุณาเปิดห้องใหม่");
    else show("Could not complete the action. Try again.", "ทำรายการไม่สำเร็จ กรุณาลองอีกครั้ง");
  }
  async function first(collection) {
    return (await HostNow.store.get(collection, { limit: 1 })).records[0];
  }
  window.quiz = { $, t, show, showError, first };
  HostNow.rt.onPresence((count) => { $("online").textContent = String(count); });
  HostNow.rt.onStatus(({ state, code }) => {
    if (state === "reconnecting") show("Reconnecting. Scan the new QR if the address changed.", "กำลังเชื่อมต่อ หากที่อยู่เปลี่ยนให้สแกน QR ใหม่");
    if (state === "closed" && code === 1001) show("The host stopped the room.", "เจ้าของเครื่องหยุดห้องแล้ว");
    if (state === "closed" && code === 4001) show("Scan the current QR to join again.", "สแกน QR ปัจจุบันเพื่อเข้าร่วมใหม่");
  });
})();
