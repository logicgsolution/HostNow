const { $, t, show, showError, first } = quiz;
let session;
let round;
let connected = false;
let submitting = false;
let retryAnswer;
let answeredRound;
const answerReceiptKey = "hostnow.party-quiz.last-answer";

function answerReceipt(roundId) {
  return [session.run_id, session.session_id, roundId].join("/");
}

function hasAnswered(roundId) {
  if (answeredRound === roundId) return true;
  try {
    return localStorage.getItem(answerReceiptKey) === answerReceipt(roundId);
  } catch {
    return false;
  }
}

function rememberAnswer(roundId) {
  answeredRound = roundId;
  try { localStorage.setItem(answerReceiptKey, answerReceipt(roundId)); } catch {}
}

function showAnswerSaved() {
  show("Answer saved.", "บันทึกคำตอบแล้ว");
}

function renderRound() {
  $("question").textContent = round?.prompt ?? t("Waiting for a question", "รอคำถามจากผู้คุมเกม");
  $("choices").replaceChildren();
  $("result").hidden = round?.phase !== "closed";
  if (!round) return;
  if (round.phase === "closed") {
    const correct = round.options[round.correct];
    $("result").textContent = t("Correct answer · ", "คำตอบที่ถูกต้อง · ") + correct +
      " · " + round.correct_count + "/" + round.total + t(" correct", " คนตอบถูก");
    return;
  }
  const answered = hasAnswered(round.round_id);
  round.options.forEach((option, index) => {
    const button = document.createElement("button");
    button.type = "button";
    button.textContent = option;
    button.disabled = !connected || submitting || answered || (retryAnswer && retryAnswer.choice !== index);
    button.addEventListener("click", () => void submitAnswer(index));
    $("choices").append(button);
  });
}

function updateRound(data) {
  if (!data || !session || data.run_id !== session.run_id) return;
  if (round?.round_id === data.round_id && round.phase === "closed" && data.phase === "open") return;
  const changedRound = round?.round_id !== data.round_id;
  if (changedRound) retryAnswer = undefined;
  round = data;
  if (!hasAnswered(data.round_id)) show("", "");
  else if (changedRound && data.phase === "open") showAnswerSaved();
  renderRound();
}

async function submitAnswer(choice) {
  if (!connected || submitting || round?.phase !== "open" || hasAnswered(round.round_id)) return;
  const roundId = round.round_id;
  submitting = true;
  renderRound();
  try {
    // Format the round's 128-bit ID as a UUID. The Store also scopes it to the session and run.
    const idempotencyKey = roundId.replace(/^([0-9a-f]{8})([0-9a-f]{4})([0-9a-f]{4})([0-9a-f]{4})([0-9a-f]{12})$/, "$1-$2-$3-$4-$5");
    const result = retryAnswer
      ? await retryAnswer.action()
      : await HostNow.store.submit("answers", { round_id: roundId, choice }, { idempotencyKey });
    retryAnswer = undefined;
    rememberAnswer(roundId);
    if (round?.round_id === roundId) showAnswerSaved();
    HostNow.rt.emit("answer_submitted", { record_id: result.record_id });
  } catch (error) {
    if (error.status === 409) rememberAnswer(roundId);
    if (round?.round_id === roundId) {
      retryAnswer = error.retry ? { action: error.retry, choice } : undefined;
      if (error.status === 409) {
        show("Your first answer is already saved.", "ระบบบันทึกคำตอบแรกของคุณแล้ว");
      } else {
        showError(error);
      }
    }
  } finally {
    submitting = false;
    renderRound();
  }
}

window.addEventListener("storage", ({ key }) => {
  if (key !== answerReceiptKey || round?.phase !== "open" || !hasAnswered(round.round_id)) return;
  showAnswerSaved();
  renderRound();
});
HostNow.rt.on("round_start", updateRound);
HostNow.rt.on("round_end", updateRound);
HostNow.rt.on("answer_received", (data) => {
  if (data?.round_id === round?.round_id) show("The Game Master received your answer.", "ผู้คุมเกมได้รับคำตอบแล้ว");
});
HostNow.rt.onStatus(({ state }) => {
  connected = state === "connected";
  if (connected) void first("game_state").then((saved) => updateRound(saved?.data)).catch(showError);
  renderRound();
});
$("language").addEventListener("change", renderRound);
renderRound();
HostNow.session().then((identity) => {
  session = identity;
  HostNow.rt.connect();
}).catch(showError);
