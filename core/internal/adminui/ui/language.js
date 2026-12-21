let uiLanguage = window.__HOSTNOW_LANGUAGE__ === "th" ? "th" : "en";

function t(english, thai) {
  return uiLanguage === "th" ? thai : english;
}

const languageButtons = document.querySelectorAll("button[data-ui-lang]");
const languageLabels = [];
for (const [source, attribute] of [["data-th", null], ["data-th-title", "title"], ["data-th-label", "aria-label"], ["data-th-alt", "alt"]]) {
  for (const element of document.querySelectorAll(`[${source}]`)) {
    languageLabels.push({
      element,
      attribute,
      english: attribute ? element.getAttribute(attribute) : element.textContent,
      thai: element.getAttribute(source),
    });
  }
}

function applyUILanguage(language) {
  language = language === "th" ? "th" : "en";
  uiLanguage = language;
  for (const button of languageButtons) button.setAttribute("aria-pressed", String(button.dataset.uiLang === language));
  document.documentElement.lang = language;
  document.title = t("HostNow — Instant Pop-up Host", "HostNow — เปิดโฮสต์ได้ทันที");
  document.getElementById("ui-language").value = language;
  for (const { element, attribute, english, thai } of languageLabels) {
    const label = t(english, thai);
    if (attribute) element.setAttribute(attribute, label);
    else element.textContent = label;
  }
}

applyUILanguage(uiLanguage);
