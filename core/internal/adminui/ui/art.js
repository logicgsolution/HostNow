// Local artwork. Only fixed shapes from this palette are inserted into the UI.
const art = (() => {
  const paths = {
    grid:"M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z",
    box:"m3 7 9-5 9 5v10l-9 5-9-5zM3 7l9 5 9-5M12 12v10",
    paint:"M21 11a9 9 0 1 0-9 10c6 0-1-7 5-7 3 0 4-1 4-3M7 10h.1M10 6h.1M15 7h.1M7 15h.1",
    clock:"M22 12A10 10 0 1 1 2 12a10 10 0 0 1 20 0M12 6v6l4 2",
    play:"M6 4v16l14-8z",
    bolt:"M14 2 4 14h7l-1 8 10-12h-7z",
    star:"m12 2 3 6 7 1-5 5 1 7-6-3-6 3 1-7-5-5 7-1z",
    pulse: "M2 12h5l3-8 4 16 3-8h5",
    battery: "M3 6h15q2 0 2 2v8q0 2-2 2H3q-1 0-1-1V7q0-1 1-1M23 10v4M6 10v4m4-4v4",
    more: "M5 12h.01M12 12h.01M19 12h.01",
    copy: "M8 8h12v13H8zM15 5V3H4v13h1",
    book: "M12 6Q8 3 2 5v14q6-2 10 1 4-3 10-1V5q-6-2-10 1v14",
    heart: "M12 21 3.7 12.5C-2 6.5 6.6-.4 12 6.2 17.4-.4 26 6.5 20.3 12.5Z",
    globe: "M22 12A10 10 0 1 1 2 12a10 10 0 1 1 20 0M2 12h20M12 2c-5 5-5 15 0 20 5-5 5-15 0-20",
    wifi: "M2 8a16 16 0 0 1 20 0M5 12a11 11 0 0 1 14 0M8 16a6 6 0 0 1 8 0M12 20h.01",
    local: "M4 4h16q2 0 2 2v10q0 2-2 2H4q-2 0-2-2V6q0-2 2-2ZM12 18v3m-4 0h8",
    down: "m6 9 6 6 6-6", right:"m9 6 6 6-6 6",
    plus: "M5 12h14M12 5v14", close: "m6 6 12 12M6 18 18 6",
    upload: "M12 15V3M7 8l5-5 5 5M3 15v4q0 2 2 2h14q2 0 2-2v-4",
    download: "M12 3v12m-5-5 5 5 5-5M3 15v4q0 2 2 2h14q2 0 2-2v-4",
    backup: "M3 5v5h5M3.6 10a9 9 0 1 1 .4 6m8-9v5l3 2",
    refresh: "M21 4v6h-6M3 20v-6h6M3.7 9a8.7 8.7 0 0 1 15-3L21 10M3 14l2.3 4a8.7 8.7 0 0 0 15-3",
    search: "M17.5 10.5a7 7 0 1 1-14 0 7 7 0 0 1 14 0ZM16 16l5 5",
    guests: "M14 8a4 4 0 1 1-8 0 4 4 0 0 1 8 0ZM2 20c0-7 15-7 15 0M17 5q5 3.2 0 6M19 15q3 1 3 5",
    check: "m5 12 4.5 4.5L19 7",
    settings: "M3 7h3m6 0h9M3 17h9m6 0h3M12 7a3 3 0 1 1-6 0 3 3 0 0 1 6 0ZM18 17a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z",
    data: "M20.5 6a8.5 3.5 0 1 1-17 0 8.5 3.5 0 1 1 17 0ZM3.5 6v12c0 4.5 17 4.5 17 0V6M3.5 12c0 4.5 17 4.5 17 0",
    trash: "M3 6h18M6 6l1 15h10l1-15M9 6V3h6v3m-5 5v6m4-6v6",
    share: "M21 5a3 3 0 1 1-6 0 3 3 0 1 1 6 0ZM9 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0ZM21 19a3 3 0 1 1-6 0 3 3 0 1 1 6 0ZM9 11l6-5m-6 7 6 5",
    lock: "M5 10h14v11H5zM8 10V7a4 4 0 1 1 8 0v3m-4 4v3",
    eye: "M2 12q10-16 20 0-10 16-20 0ZM15 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0Z",
    hide: "M3 3l18 18M9 5q7-2 13 7l-3 4M5 8l-3 4q6 9 13 7",
    arrowUp:"M12 20V4m-7 7 7-7 7 7", arrowDown:"M12 4v16m-7-7 7 7 7-7",
    edit:"M3 21l1-5L17 3q1-1 2 0l2 2q1 1 0 2L8 20zM15 5l4 4",
    info:"M22 12A10 10 0 1 1 2 12a10 10 0 1 1 20 0M12 11v5M12 7.5v.1"
  };
  const icon = key => `<svg viewBox="0 0 24 24" class="ic ic-${key}" aria-hidden="true"><path d="${paths[key]}"/></svg>`;
  const tiles = {
    "moon-village":["game",`<circle cx="34" cy="27" r="19" fill="#ffe5a2"/><path d="m14 13 14 10h8l14-10-3 21 5 7-9 1-11 12-11-12-9-1 5-7z" fill="#192340"/><path fill="#fff0ca" d="m21 31 9 3-2 3-5-2zm22 0-9 3 2 3 5-2zM28 43h8l-4 4z"/>`],
    "survey-studio":["garden",`<rect x="14" y="10" width="36" height="44" rx="6" fill="#fffbeb"/><path d="M22 23h20M22 32h9M22 41h6" stroke="#22735b" stroke-width="3.5" fill="none"/><path d="m32 47 2-8 16-18q4-3 7 2l-1 4-17 18Z" fill="#ff965c" stroke="#125242" stroke-width="2.2"/>`],
    "smart-cafe": ["coffee",`<path d="M43 27h4c11 0 7 14-4 14" stroke="#fff7e4" stroke-width="4.5" fill="none"/><path d="M13 25h33v8q0 14-16 14T13 33Z" fill="#fff6dd"/><ellipse cx="29.5" cy="25" rx="16.5" ry="5" fill="#ffefd3"/><ellipse cx="29.5" cy="25.6" rx="13.4" ry="3.2" fill="#8b3f25"/><path d="M23 17q-3-3 0-6m7 5q-3-4 0-8m7 9q-3-3 0-6M13 50q17 4 35 0" stroke="#fff5d9" stroke-width="3" fill="none"/>`],
    "party-quiz-battle":["game",`<path fill="#f9efff" d="M13 26q3-10 12-7 7 3 14 0 9-3 12 7l4 16q1 12-9 7l-8-8H26l-8 8q-10 5-9-7Z"/><path d="M17 30h11m-5.5-5.5v11" stroke="#7a46df" stroke-width="4"/><circle cx="44" cy="27" r="3.1" fill="#ff6388"/><circle cx="38" cy="33" r="3.1" fill="#7a46df"/>`],
    "event-survey":["form",`<g transform="rotate(8 32 32)"><rect x="16" y="12" width="32" height="42" rx="6" fill="#f4fbff"/><rect x="24" y="9" width="16" height="8" rx="3" fill="#b1eaff"/><path stroke="#2d72dd" stroke-width="3" d="m22 26 2 2 4-5m4 3h9M22 36h19M22 44h12" fill="none"/></g>`],
    "live-presence":["pulse",`<circle cx="32" cy="32" r="6.5" fill="#fff"/><path stroke="#fff" stroke-width="4" fill="none" d="M22 22a14 14 0 0 0 0 20m20 0a14 14 0 0 0 0-20M16 16a22 22 0 0 0 0 32m32 0a22 22 0 0 0 0-32"/>`],
    "counter-orders":["bread",`<g transform="rotate(-12 32 32)"><path d="M11 42Q1 24 22 18l2 22-10 7Zm42 0q10-18-11-24l-2 22 10 7Z" fill="#ffe299"/><path d="M13 20q18-13 38 0l-9 21H22Z" fill="#fff7dc"/><path d="M22 15q10-5 20 0l-5 26H27Z" fill="#ffdc8d"/><path stroke="#cc651a" stroke-width="2.8" d="m22 16 4 24m16-24-4 24"/></g>`],
    "pair-garden":["garden",`<rect x="13" y="14" width="28" height="36" rx="5" transform="rotate(-15 27 32)" fill="#b2ffd4"/><g transform="rotate(12 37 32)"><rect x="23" y="14" width="28" height="36" rx="5" fill="#f6fff2" stroke="#31ba88" stroke-width="2"/><path fill="#14a27b" d="M31 40Q22 27 45 22q0 16-11 16l5-9-9 14Z"/></g>`],
    "class-check-in":["class",`<path d="M17 32v10q14 12 30 0V32Z" fill="#baeaff"/><path fill="#fff" d="m6 27 26-13 26 13-26 12Z"/><path d="M53 29v13" stroke="white" stroke-width="3"/><circle cx="53" cy="43" r="3" fill="#fff"/>`],
    "event-registration":["ticket",`<g transform="rotate(-16 32 32)"><path fill="#fff4f3" d="M10 17h44v10q-10 5 0 10v10H10V37q10-5 0-10Z"/><path stroke="#fa6082" stroke-width="3" stroke-dasharray="3 5" d="M40 18v27"/><path fill="#fa6082" d="m26 23 3 6 6 1-5 5 1 6-5-3-6 3 1-7-4-4 6-1Z"/></g>`],
    page:["violet",`<path d="M10 25h12l25-12v38L22 39H10Z" fill="#fff"/><path d="M19 38l4 12m29-24v11" stroke="#eedfff" stroke-width="5"/>`],
    form:["aqua",`<path fill="#fff" d="m32 9 24 13-24 13L8 22Z"/><path d="m10 32 22 12 22-12M10 41l22 12 22-12" fill="none" stroke="#dcfffa" stroke-width="4"/>`],
  };
  const tile = (id, type = "") => {
    const known = Object.prototype.hasOwnProperty.call(tiles, id);
    const fallback = type === "party_game" ? tiles["party-quiz-battle"] : type === "static" ? tiles.page : tiles.form;
    const [base, paths] = known ? tiles[id] : fallback;
    // Keep the same color for an imported app when users reorder the library.
    const palette = ["aqua","game","form","pulse","garden","bread","violet","class"];
    const seed = [...String(id)].reduce((sum,c) => (sum * 31 + c.charCodeAt(0)) >>> 0, 0);
    const key = known || !id ? base : palette[seed % palette.length];
    return `<span aria-hidden="true" class="app-tile tile-${key}"><svg viewBox="0 0 64 64">${paths}</svg></span>`;
  };
  for (const item of document.querySelectorAll("[data-icon]")) {
    item.insertAdjacentHTML("afterbegin",icon(item.dataset.icon));
  }
  return {icon, tile};
})();
