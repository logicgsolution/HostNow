"use strict";
const form = document.querySelector("form");
const send = form.querySelector("button");
const statusLine = document.querySelector("[role=status]");
form.addEventListener("submit", async event => {
  event.preventDefault();
  if (send.disabled) return;
  const data = new FormData(form);
  send.disabled = true;
  statusLine.textContent = "กำลังส่ง · Sending…";
  try {
    await HostNow.store.submit("responses", {
      rating: Number(data.get("rating")),
      comment: data.get("comment").trim()
    });
    form.hidden = true;
    statusLine.textContent = "ขอบคุณสำหรับคำตอบ · Thank you!";
  } catch {
    statusLine.textContent = "ส่งไม่ได้ ตรวจการเชื่อมต่อหรือดูว่าเคยส่งแล้วหรือยัง · Check your connection or whether you already submitted.";
    send.disabled = false;
  }
});
