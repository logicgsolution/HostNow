const { $, t, show, showError, first } = quiz;
let session;
let stateRecord;
let secretRecord;
let round;
let connected = false;
let busy = false;
const answers = new Map();

function renderRound() {
  const open = round?.phase === "open";
  $("round-form").hidden = !!open;
  $("live-round").hidden = !open;
  $("start-round").disabled = !connected || busy;
  $("end-round").disabled = !connected || busy;
  $("current-question").textContent = round?.prompt ?? "";
  $("answer-count").textContent = t("Answers received · ", "ได้รับคำตอบ · ") + answers.size;
}

function rememberAnswer(record) {
  if (record?.data.round_id !== round?.round_id || answers.has(record.session_id)) return false;
  answers.set(record.session_id, record.data.choice);
  return true;
}

async function loadAnswers(before = Infinity) {
  answers.clear();
  let cursor;
  do {
    const page = await HostNow.store.get("answers", { limit: 50, cursor });
    for (const record of page.records) {
      if (Date.parse(record.created_at) <= before) rememberAnswer(record);
    }
    cursor = page.next_cursor;
  } while (cursor);
}

async function save(collection, data, record) {
  const result = await HostNow.store.set(collection, data, { recordId: record?.record_id });
  return { record_id: result.record_id, data };
}

$("round-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!connected || busy || round?.phase === "open") return;
  const prompt = $("prompt").value.trim();
  const options = ["choice-a", "choice-b", "choice-c"].map((id) => $(id).value.trim());
  if (!prompt || options.some((option) => !option)) {
    show("Enter a question and all three choices.", "กรอกคำถามและตัวเลือกทั้งสามข้อ");
    return;
  }
  const id = [...crypto.getRandomValues(new Uint8Array(16))]
    .map((byte) => byte.toString(16).padStart(2, "0")).join("");
  const next = { round_id: id, run_id: session.run_id, prompt, options, phase: "open" };
  busy = true;
  renderRound();
  try {
    secretRecord = await save("round_secret", {
      round_id: next.round_id, correct: Number($("correct").value),
    }, secretRecord);
    stateRecord = await save("game_state", next, stateRecord);
    round = next;
    answers.clear();
    HostNow.rt.emit("round_start", next);
    show("Round started.", "เริ่มรอบแล้ว");
  } catch (error) {
    showError(error);
  } finally {
    busy = false;
    renderRound();
  }
});

$("end-round").addEventListener("click", async () => {
  if (!connected || busy || round?.phase !== "open") return;
  if (secretRecord?.data.round_id !== round.round_id) {
    show("The correct choice for this round is unavailable.", "ไม่พบเฉลยของรอบนี้");
    return;
  }
  const closedAt = Date.now();
  busy = true;
  renderRound();
  try {
    await loadAnswers(closedAt);
    const correct = secretRecord.data.correct;
    const result = {
      ...round, phase: "closed", correct, total: answers.size,
      correct_count: [...answers.values()].filter((choice) => choice === correct).length,
    };
    stateRecord = await save("game_state", result, stateRecord);
    round = result;
    HostNow.rt.emit("round_end", result);
    show("Results shared with the room.", "แสดงผลให้ผู้เล่นทั้งห้องแล้ว");
  } catch (error) {
    showError(error);
  } finally {
    busy = false;
    renderRound();
  }
});

HostNow.rt.on("answer_submitted", async (message, source) => {
  const recordId = message?.record_id;
  if (round?.phase !== "open" || busy || answers.has(source.sessionId) ||
      typeof recordId !== "string" || !/^[0-9a-f-]{36}$/.test(recordId)) return;
  try {
    const record = await HostNow.store.get("answers", { recordId });
    if (record.session_id === source.sessionId && rememberAnswer(record)) {
      HostNow.rt.sendTo(source.sessionId, "answer_received", { round_id: round.round_id });
      renderRound();
    }
  } catch (error) {
    if (![404, 429].includes(error.status)) showError(error);
  }
});
HostNow.rt.onStatus(({ state }) => {
  connected = state === "connected";
  renderRound();
});
$("language").addEventListener("change", renderRound);

async function loadGameMaster() {
  try {
    session = await HostNow.session();
    if (session.role !== "GM") {
      show("Open Game Master from the HostNow dashboard.", "เปิดหน้าผู้คุมเกมจากแดชบอร์ด HostNow");
      return;
    }
    [stateRecord, secretRecord] = await Promise.all([first("game_state"), first("round_secret")]);
    if (stateRecord?.data.run_id === session.run_id) {
      round = stateRecord.data;
      if (round.phase === "open") await loadAnswers();
    }
    HostNow.rt.connect();
    renderRound();
  } catch (error) {
    showError(error);
  }
}
void loadGameMaster();
