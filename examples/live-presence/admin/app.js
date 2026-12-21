"use strict";
const $=id=>document.getElementById(id);
const esc=s=>String(s??"").replace(/[&<>"']/g,ch=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[ch]));
let english=false;
try{
  const language=new URLSearchParams(location.search).get("lang")||localStorage.getItem("hostnow.live-presence.language");
  english=language==="en";
}catch{}
const t=(th,en)=>english?en:th;
const icon=(name,size=20)=>`<svg aria-hidden="true" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">${{
  chat:'<path d="M20 13a8 8 0 0 1-9 6L4 21l1-5a8.5 8.5 0 1 1 15-3Z"/><path d="M8 10h8M8 14h5"/>',
  star:'<path d="m12 2 3 6 7 1-5 5 1 7-6-3-6 3 1-7-5-5 7-1Z"/>',
  trophy:'<path d="M7 3h10v7a5 5 0 1 1-10 0ZM7 5H3v2a5 5 0 0 0 5 5m9-7h4v2a5 5 0 0 1-5 5m-4 3v5m-5 1h10"/>',
  users:'<circle cx="9" cy="8" r="3.5"/><path d="M2 20c0-9 14-9 14 0m0-16q7 4 0 8m2 2q4 1 4 6"/>',
  send:'<path d="m3 3 19 9-19 9 3-9Zm3 9h15"/>',
  close:'<path d="M6 6l12 12M6 18 18 6"/>',
  arrow:'<path d="M3 12h18m-7-7 7 7-7 7"/>',
  clock:'<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
  edit:'<path d="m5 15-1 5 5-1L21 7l-4-4ZM14 6l4 4"/>',
  plus:'<path d="M12 4v16M4 12h16"/>',
  check:'<path d="m4 12 5 5L20 6"/>',
  bolt:'<path d="M14 2 4 14h7l-1 8 10-13h-7Z"/>',
  vote:'<path d="M4 19V9h3v10zm7 0V4h3v15zm7 0v-6h3v6z"/>',
  down:'<path d="M12 3v18m-7-7 7 7 7-7"/>'
}[name]}</svg>`;
const avatar=i=>`<span class="face">${Faces.art(i)}</span>`;
const logo=`<svg width="34" height="34" viewBox="0 0 40 40" aria-hidden="true"><path fill="#5642cb" d="M3 16C3-2 37-3 37 17C37 29 27 33 17 32L6 38 8 28Q3 24 3 16Z"/><path d="m22 5-11 14h7l-1 9L29 13h-8Z" fill="#ffe188"/></svg>`;
let session,admin=false,me=null,connected=false,ready=false,stopped=false,online=0,closedReason="";
let lines=[],scores=[],round=null,choice=null,earned=null,chosen=0,tab="chat";
let totals=[],showTotals=true,older=false,previousLines=[],pages=[],roomClosed=false;
let deadline=0,timer=null,waiting=false,joinName="",draft="",sending="",toastID,waitTimer,syncTimer;
const mobile=matchMedia("(max-width: 850px)");
const rt=HostNow.rt;

function toast(message) {
  clearTimeout(toastID);
  const el=$("toast");
  el.textContent=message; el.hidden=false;
  if($("modal").open) $("modal").append(el);else document.body.append(el);
  toastID=setTimeout(()=>{el.hidden=true;document.body.append(el)},3600);
}
function clearWait(){
  waiting=false;
  clearTimeout(waitTimer);
}
function send(op,body={},lock=false){
  if(!connected||!ready||stopped||!rt.emit("live_room",{op,...body})){
    toast(t("รอเชื่อมต่อกับห้องอีกครั้ง","Wait for reconnection"));return false;
  }
  if(lock){
    waiting=true;
    clearTimeout(waitTimer);
    waitTimer=setTimeout(()=>{
      clearWait();
      requestState();
    },5000);
  }
  return true;
}
function header(){
  document.documentElement.lang=english?"en":"th";
  $("top").innerHTML=`<div class="brand">${logo}Live Room${admin?`<small>${t("แอดมิน","Host")}</small>`:""}</div>
    <span class="presence" id="presence" role="status"></span>
    <button type="button" id="lang" aria-label="${t("Switch to English","เปลี่ยนเป็นภาษาไทย")}">${t("EN","ไทย")}</button>`;
  statusBar();
  $("lang").onclick=()=>{
    english=!english;
    try{localStorage.setItem("hostnow.live-presence.language",english?"en":"th")}catch{}
    header();
    draw();
  };
}
function statusBar(){
  if(!$("presence"))return;
  $("presence").className="presence"+(ready&&connected?" online":"");
  $("presence").textContent=stopped||roomClosed?t("ปิดห้องแล้ว","Closed"):ready&&connected?online+" "+t("ออนไลน์","online"):t("กำลังเชื่อมต่อ","Connecting");
  if($("send"))$("send").disabled=!ready||!!sending||isMuted;
  if($("compose"))$("compose").disabled=isMuted;
  if($("react"))$("react").disabled=isMuted;
  if($("join"))$("join").disabled=!ready||waiting;
}
function landing(){
  $("main").className="entry";
  $("main").innerHTML=`<div class="welcome">
    <section class="poster">
      <div class="art"><span>${Faces.art(12)}</span><span>${Faces.art(0)}</span><span>${Faces.art(2)}</span><span>${Faces.art(1)}</span><i>✦</i><i>✦</i><i>✦</i></div>
      <h1>${t("คุยกันสักหน่อย<br>แล้วมาดวลกัน","Say hello.<br>Play a round.")}</h1>
      <p>${t("คุยกับเพื่อน โหวต และแข่งตอบคำถาม ยิ่งตอบถูกไว ยิ่งได้แต้มเยอะ","Chat with friends, vote and race to answer. The faster you get it right, the more you score.")}</p>
    </section>
    <form id="entry" autocomplete="off">
      <h2>${t("วันนี้คุณเป็นใคร","Who are you today?")}</h2>
      <label for="name">${t("ชื่อเล่นในห้อง","Your nickname")}</label>
      <div class="name-field"><span id="chosen">${avatar(chosen)}</span><input id="name" value="${esc(joinName)}" maxlength="24" required placeholder="${t("พิมพ์ชื่อเล่น","Enter a nickname")}" enterkeyhint="go"></div>
      <fieldset><legend>${t("เลือกตัวละคร","Pick a character")}</legend>
      <div class="characters">${Faces.names.map((names,i)=>`<button type="button" aria-pressed="${i===chosen}" data-face="${i}" aria-label="${names[+english]}" title="${names[+english]}">${avatar(i)}</button>`).join("")}</div></fieldset>
      <button class="primary" id="join">${t("เข้าห้อง","Join room")} ${icon("arrow")}</button>
      <button type="button" class="link" id="return-player">${t("มีรหัสกลับเข้าเล่น","Rejoin with code")}</button>
      <small class="note">${t("โฮสต์เก็บแชทให้คนที่เข้าทีหลังอ่านได้จนกว่าจะลบหรือยุติห้อง ชื่อ ตัวละคร และคะแนนสะสมจะอยู่กับโฮสต์","The host saves chat for future members until it is deleted or the room ends. Names, characters and cumulative scores stay on the host.")}</small>
    </form></div>`;
  $("return-player").onclick=returnPanel;
  $("name").oninput=e=>joinName=e.target.value;
  $("entry").onclick=e=>{
    const button=e.target.closest("[data-face]");
    if(!button)return;
    chosen=Number(button.dataset.face);
    $("chosen").innerHTML=avatar(chosen);
    document.querySelectorAll("[data-face]").forEach(b=>b.setAttribute("aria-pressed",String(b===button)));
  };
  $("entry").onsubmit=e=>{
    e.preventDefault();
    if(waiting)return;
    joinName=$("name").value.trim();
    if(!joinName){$("name").focus();return}
    send("join",{name:joinName,avatar:chosen},true);
    statusBar();
  };
  statusBar();
}
function selectTab(value){
  tab=value;
  $("main").dataset.tab=tab;
  document.querySelectorAll("[data-tab-btn]").forEach(b=>b.setAttribute("aria-pressed",String(b.dataset.tabBtn===tab)));
  if(value==="chat")scrollLatest();
}
function scrollLatest(){
  if(pages.length){pages=[];previousLines=[];paintLog()}
  const log=$("messages");
  if(log)log.scrollTop=log.scrollHeight;
  if($("unread"))$("unread").hidden=true;
  if($("chat-tab"))$("chat-tab").classList.remove("notice");
}
function lineHTML(line){
  const own=line.user.id===me?.id;
  const host=line.user.id==="host";
  const date=new Date(line.at),locale=english?"en-GB":"th-TH";
  const time=(date.toDateString()===new Date().toDateString()?"":date.toLocaleDateString(locale,{day:"numeric",month:"short"})+" ")+date.toLocaleTimeString(locale,{hour:"2-digit",minute:"2-digit",hour12:false});
  return `<div data-line="${line.seq}" class="line ${own?"own":""}">${avatar(line.user.avatar)}<div class="bubble"><div class="meta"><bdi>${host?t("ผู้ดูแลห้อง","Room host"):esc(line.user.name)}</bdi>${host?'<b>HOST</b>':""}<time>${esc(time)}</time>${admin?`<button data-manage="${line.seq}" aria-label="${t("ดูแลข้อความ","Manage message")}">•••</button>`:""}</div><p dir="auto">${esc(line.text)}</p></div></div>`;
}
function logHTML(){
  const earlier=pages.length>0;
  const log=earlier?previousLines:lines;
  const more=earlier?pages.at(-1).more:older;
  const button=more&&log.length?`<button type="button" id="older" class="link">${icon("clock",16)}${t("อ่านข้อความก่อนหน้า","Load earlier messages")}</button>`:"";
  const empty=earlier?t("ข้อความหน้านี้ถูกลบแล้ว","These messages have been removed."):`<div class="empty" id="empty-chat">${avatar(3)}<h3>${t("ทักเพื่อนในห้องกัน","Say hello to the room")}</h3><p>${t("สมาชิกที่เข้าทีหลังอ่านแชทได้จนกว่าแอดมินจะลบหรือยุติห้อง","Members can read earlier messages until the host deletes them or ends the room.")}</p></div>`;
  return button+(log.length?log.map(lineHTML).join(""):empty);
}
function paintLog(){
  if(!$("messages"))return;
  $("messages").innerHTML=logHTML();
  $("browse-chat").hidden=!pages.length;
  $("newer").hidden=pages.length<2;
}
function fetchEarlier(seq){
  if(!seq||!send("older",{seq}))return;
  if($("older"))$("older").disabled=true;
}
function olderPage(p){
  if(!me||!$("messages"))return;
  if(!$("older")?.disabled&&pages.at(-2)?.before!==p.before)return;
  const back=pages.at(-2)?.before===p.before;
  if(back)pages.pop();
  else if(p.chat?.length)pages.push({before:p.before});
  if(p.chat?.length){
    previousLines=p.chat;pages.at(-1).more=p.older;
  }else if(!back&&pages.length)pages.at(-1).more=false;
  else{pages=[];previousLines=[];older=false}
  paintLog();
  const log=$("messages");log.scrollTop=back?0:log.scrollHeight;
}
function acceptLine(line){
  if(!me || lines.at(-1)?.seq>=line.seq)return;
  const log=$("messages");
  const own=line.user.id===me.id;
  const bottom=log.scrollHeight-log.scrollTop-log.clientHeight<62;
  if(own&&line.text===sending){
    if($("compose").value.trim()===sending){$("compose").value="";draft=""}
    sending="";statusBar();
  }
  lines.push(line);
  if(lines.length>150){
    lines.shift();older=true;
    if(!pages.length)log.querySelector(".line")?.remove();
  }
  if(pages.length){
    if(own)scrollLatest();
    else $("unread").hidden=false;
    return;
  }
  $("empty-chat")?.remove();
  log.insertAdjacentHTML("beforeend",lineHTML(line));
  if(older&&!$("older"))log.insertAdjacentHTML("afterbegin",`<button type="button" id="older" class="link">${icon("clock",16)}${t("อ่านข้อความก่อนหน้า","Load earlier messages")}</button>`);
  if(mobile.matches&&tab!=="chat")$("chat-tab").classList.add("notice");
  else if(own||bottom)scrollLatest();
  else $("unread").hidden=false;
}
function draw(){
  if(stopped){drawEnding(closedReason);return}
  if(roomClosed){drawClosed();return}
  if(displayOnly){if(ready)drawProjection();return}
  if(!me){if(ready&&!admin)landing();return}
  $("main").className=admin?"layout control":"layout player";
  const controls=admin?`<section class="panel library" id="library"></section>`:"";
  $("main").innerHTML=`<nav>${[["chat","chat",t("แชท","Chat")],["game","bolt",admin?t("คุมเกม","Host"):t("เกม","Game")],["rank","trophy",t("อันดับ","Scores")]].map(([id,s,label])=>`<button type="button" id="${id}-tab" data-tab-btn="${id}">${icon(s,18)}${label}</button>`).join("")}</nav>
    ${controls}
    <section class="panel chat">
      <div class="panelhead"><h2>${icon("chat")}${t("คุยในห้อง","Room chat")}</h2>
      <button class="who" id="who">${avatar(me.avatar)}<bdi>${admin?t("จัดการห้อง","Manage room"):esc(me.name)}</bdi>${admin?"":`<small>${t("รหัส","Code")}</small>`}</button></div>
      <div id="return-game"></div>
      <div id="browse-chat" hidden><button class="link" id="newer">${t("หน้าถัดไป","Newer messages")}</button><button id="latest" class="link">${t("กลับไปล่าสุด","Latest messages")} ${icon("down",16)}</button></div>
      <div id="messages" role="log" aria-live="polite">${logHTML()}</div>
      <button id="unread" hidden>${icon("down",16)}${t("ข้อความใหม่","New messages")}</button>
      <div id="reaction-stack" aria-hidden="true"></div>
      ${admin?"":`<div id="reactions" hidden>${reactions.map((r,i)=>`<button data-face-reaction="${i}">${r}</button>`).join("")}</div>`}
      <form id="composer" autocomplete="off">${admin?"":`<button id="react" type="button" aria-label="${t("ส่งปฏิกิริยา","React")}">☺</button>`}<input autocomplete="off" id="compose" value="${esc(draft)}" placeholder="${t("พิมพ์ข้อความ…","Write a message…")}" aria-label="${t("ข้อความ","Message")}" maxlength="350" enterkeyhint="send"><button id="send" class="primary" aria-label="${t("ส่ง","Send")}">${icon("send",21)}</button></form>
    </section>
    <aside><section id="game" class="panel"></section><section id="rank" class="panel"></section></aside>`;
  wireChat();
  $("messages").addEventListener("click",e=>{
    if(e.target.closest("#older"))fetchEarlier((pages.length?previousLines:lines)[0]?.seq);
  });
  $("latest").onclick=scrollLatest;
  $("newer").onclick=()=>fetchEarlier(pages.at(-2)?.before);
  $("compose").oninput=e=>draft=e.target.value;
  $("composer").onsubmit=e=>{
    e.preventDefault();
    const text=$("compose").value.trim();
    if(!text||sending||isMuted)return;
    if(send("chat",{text})){
      sending=text;
      statusBar();
      setTimeout(()=>{if(sending===text){sending="";statusBar()}},4000);
      $("compose").focus();
    }
  };
  $("unread").onclick=scrollLatest;
  document.querySelectorAll("[data-tab-btn]").forEach(btn=>btn.onclick=()=>selectTab(btn.dataset.tabBtn));
  if(admin)Control.render();
  drawGame();drawRank();selectTab(tab);statusBar();
  requestAnimationFrame(scrollLatest);
}
function rankRows(list){
  const sorted=[...list].sort(winnerOrder);
  let position=0;
  return sorted.map((u,i)=>{
    if(!i||u.points!==sorted[i-1].points||u.correct!==sorted[i-1].correct)position=i+1;
    return `<div class="rankline ${u.id===me?.id?"mine":""}"><b>${position}</b>${avatar(u.avatar)}<span><bdi>${esc(u.name)}</bdi><small>${stat(u)}</small></span><strong>${u.points}</strong></div>`;
  }).join("");
}
function drawRank(){
  if(!$("rank"))return;
  const list=showTotals?totals:scores;
  const total=totals.find(u=>u.id===me?.id)?.points||0;
  $("rank").innerHTML=`<div class="panelhead"><h2>${icon("trophy")}${t("อันดับ","Leaderboard")}</h2>${admin?`<button id="history" class="link">${t("ย้อนหลัง","History")}</button>`:`<strong class="pill">${t("สะสม","Total")} ${total} ${t("แต้ม","pts")}</strong>`}</div>
    <div class="toggle score-tabs"><button id="total-tab" aria-pressed="${showTotals}">${t("คะแนนสะสม","All time")}</button><button id="current-tab" aria-pressed="${!showTotals}">${match.id?t("เกมนี้","This game"):t("คำถามเดี่ยว","Single quizzes")}</button></div>
    ${summary(list,showTotals)}<div class="list">${list.length?rankRows(list):`<p class="hint">${t("อันดับจะปรากฏเมื่อจบคำถามแรก","Results appear after the first quiz question.")}</p>`}</div>`;
  $("current-tab").onclick=()=>{showTotals=false;drawRank()};
  $("total-tab").onclick=()=>{showTotals=true;drawRank()};
  if(admin)$("history").onclick=()=>Control.history();
}
function updateTimer(){
  clearTimeout(timer);
  if(!round||round.closed||!$("seconds"))return;
  const remain=round.paused?round.frozenLeft:Math.max(0,deadline-performance.now());
  $("seconds").textContent=Math.ceil(remain/1000)+" "+t("วิ","s");
  $("timer").style.width=(Math.min(1,remain/(round.seconds*1000))*100)+"%";
  if(!remain)document.querySelectorAll("[data-answer]").forEach(b=>b.disabled=true);
  else if(!round.paused)timer=setTimeout(updateTimer,180);
}
function drawGame(){
  clearTimeout(timer);
  const game=$("game");
  if(!game)return;
  $("return-game").innerHTML="";
  $("game-tab").classList.toggle("notice",!!round&&!round.closed&&choice===null&&!admin);
  if(!round&&match.id){
    game.innerHTML=stageHTML();bindStage();
    $("return-game").innerHTML=`<button id="back-game">${icon("bolt",17)}${esc(match.title)} ${icon("arrow",16)}</button>`;
    $("back-game").onclick=()=>selectTab("game");
    if(admin)Control.refresh();return;
  }
  if(!round){
    game.innerHTML=`<div class="rest"><span class="sticker">${icon("bolt",27)}</span><h3>${admin?t("เลือกข้อเพื่อเริ่มเกม","Choose a question to start"):t("รอคำถามจากผู้ดูแล","Waiting for the host")}</h3>
      <p>${t("ตอบทัน 10 แต้ม ตอบถูกเพิ่ม 90 แต้ม ยิ่งไวได้โบนัสอีกถึง 50 แต้ม โหวตไม่มีคะแนน","Answer in time for 10 points. Get 90 more for a correct answer and up to 50 for speed. Polls are unscored.")}</p></div>`;
    if(admin)Control.refresh();
    return;
  }
  const live=!round.closed;
  const mode=round.poll?t("โหวต","Poll"):t("ตอบไวได้แต้ม","Quick quiz");
  const label=live?mode:t("ผล","Results")+" · "+mode;
  $("return-game").innerHTML=`<button id="back-game">${icon(round.poll?"vote":"bolt",17)}<span>${esc(round.question)}</span>${icon("arrow",16)}</button>`;
  $("back-game").onclick=()=>selectTab("game");
  const selected=choice!==null;
  const canPlay=!admin&&live&&!selected&&!round.paused&&!mine()?.out;
  const disabled=!canPlay||waiting||!ready;
  const choices=round.choices.map((v,i)=>{
    const winner=!live&&!round.poll&&round.correct===i;
    const percent=live||!round.count?0:Math.round(100*round.votes[i]/round.count);
    const picked=choice===i;
    return `<button type="button" data-answer="${i}" class="answer ${picked?"picked":""} ${winner?"winner":""}" ${disabled?"disabled":""}>
      ${live?"":`<span class="bar" style="width:${percent}%"></span>`}<b>${"ABCD"[i]}</b><span class="answer-text">${esc(v)}${picked?`<small>${t("คุณเลือก","Your pick")}</small>`:""}</span>${winner?icon("check",18):""}${live?"":`<span class="pct">${percent}%</span>`}</button>`;
  }).join("");
  let result="";
  if(!live){
    if(!round.poll)result=`<div class="outcome">${selected?(choice===round.correct?t("ถูกต้อง!","Correct!"):t("คำตอบที่ถูก","Correct answer")+" "+"ABCD"[round.correct])+` <b>+${earned||0} ${t("แต้ม","pts")}</b>`:t("เฉลย","Correct answer")+" "+"ABCD"[round.correct]}</div>`;
    else result=`<p>${t("ผลโหวต · ไม่มีคะแนน","Poll results · No points")}</p>`;
  }else if(!admin){
    result=`<p class="status-note">${selected?t("รับคำตอบแล้ว รอผลได้เลย","Answer received. Waiting for results."):waiting?t("กำลังส่ง…","Submitting…"):round.poll?t("เลือกได้ครั้งเดียว ไม่มีคะแนน","Vote once. No points."):t("เลือกได้ครั้งเดียว ตอบไวได้โบนัส","One choice. Faster answers earn a bonus.")}</p>`;
  }
  game.innerHTML=`<div class="activity"><div class="activity-top"><b>${icon(round.poll?"vote":"bolt",16)}${label}</b>${live?'<strong id="seconds"></strong>':""}</div>
    ${live?'<div class="track"><i id="timer"></i></div>':""}
    <h3>${esc(round.question)}</h3>
    <div class="answers">${choices}</div>${result}
    <div class="activity-foot"><span>${icon("users",16)} <span id="count">${round.count}</span> ${t("คำตอบ","responses")}</span>
    ${admin?`<button id="finish" class="secondary" ${waiting?"disabled":""}>${live?t("ปิดรับและดูผล","End & reveal"):t("ปิดผล","Dismiss")}</button>`:`<button class="link" id="back-chat">${t("กลับไปคุย","Back to chat")}</button>`}</div></div>`;
  if(admin){
    $("finish").onclick=()=>{if(!waiting&&send(live?"finish":"dismiss",{round:round.id},true))$("finish").disabled=true};
    Control.refresh();
  }else{
    $("back-chat").onclick=()=>{selectTab("chat");$("compose").focus()};
    document.querySelectorAll("[data-answer]").forEach(b=>b.onclick=()=>{
      if(!waiting&&choice===null&&send("answer",{round:round.id,choice:Number(b.dataset.answer)},true))drawGame();
    });
  }
  decorateRound();updateTimer();
}
function requestState(){
  if(!connected||stopped)return;
  clearTimeout(syncTimer);
  rt.emit("live_room",{op:displayOnly?"watch":"sync"});
  syncTimer=setTimeout(()=>{if(!ready)stopView("version")},8500);
}
function receive(p){
  if(stopped)return;
  switch(p.op){
  case "state":
  case "welcome":{
    clearTimeout(syncTimer);clearWait();
    if(p.op==="welcome"&&!p.v3||p.op==="state"&&!p.match){stopView("version");return}
    const previous=round?.id;
    const joined=!me&&p.me&&!admin&&!$("claim");
    roomClosed=!!p.closed||p.match?.phase==="closed";
    pages=[];previousLines=[];older=!!p.older;totals=p.totals||[];
    showTotals=!p.match?.id;
    setMatch(p);myCode=p.pass||(roomClosed?myCode:"");isMuted=!!p.muted;isReady=!!p.ready;blocked=p.blocked||[];
    if(p.me&&$("claim"))$("modal").close();
    ready=true;
    sending="";
    me=admin?{id:"host",avatar:-1}:p.me;
    lines=p.chat||[];scores=p.scores||[];
    round=p.round?{...p.round,correct:p.correct,votes:p.votes,frozenLeft:p.left}:null;
    choice=p.choice??null;earned=p.earned??null;
    deadline=performance.now()+(p.left||0);
    if(round&&!round.closed&&round.id!==previous||match.id&&!round)tab="game";
    if(!displayOnly&&!admin&&round&&!round.closed&&!round.paused)send("seen",{round:round.id});
    statusBar();draw();
    if(admin&&!roomClosed)Control.load();
    if(joined&&!round&&!match.id)toast(t("แตะชื่อของคุณเพื่อเก็บรหัสสะสมคะแนนครั้งหน้า","Tap your name to save your code for next time."));
    break;
  }
  case "game":{
    clearWait();const same=round&&p.round&&round.id===p.round.id;
    const wasClosed=roomClosed;
    if(match.id!==p.match.id)showTotals=!p.match.id;
    setMatch(p);scores=p.scores||[];totals=p.totals||[];
    roomClosed=match.phase==="closed";
    if(roomClosed||wasClosed){
      if($("modal").open)$("modal").close();
      lines=[];older=false;pages=[];previousLines=[];draft="";sending="";round=null;choice=null;earned=null;tab="chat";
      if(!admin)me=null;
      statusBar();draw();
      if(admin&&!roomClosed)Control.load();
      break;
    }
    round=p.round?{...p.round,correct:p.correct,votes:p.votes,frozenLeft:p.left}:null;
    if(!same){choice=null;earned=null}
    deadline=performance.now()+(p.left||0);
    if(displayOnly){drawProjection();break}
    if(!admin&&round&&!round.closed&&!round.paused&&!same)send("seen",{round:round.id});
    drawGame();drawRank();
    if(!same){$("compose")?.blur();selectTab(!round&&!match.id?"chat":"game");$("main").scrollTop=0}
    break;
  }
  case "theme":match.theme=p.theme;document.body.dataset.theme=p.theme;clearWait();break;
  case "ready":
    match.ready=p.count;match.players=p.players||[];if($("roster"))$("roster").innerHTML=rosterHTML();
    if(p.player===me?.id){isReady=p.value;clearWait();drawGame()}
    if($("ready-count"))$("ready-count").textContent=p.count;
    break;
  case "remove":case "mute":case "reaction":socialEvent(p);break;
  case "older":olderPage(p);break;
  case "clear_chat":
    lines=[];previousLines=[];pages=[];older=false;
    if($("messages")){paintLog();$("unread").hidden=true;$("reaction-stack").replaceChildren()}
    if($("remove")||$("manage-room"))$("modal").close();
    toast(t("ลบแชททั้งหมดแล้ว","Chat cleared"));break;
  case "clear_scores":
    if($("records")||$("manage-room"))$("modal").close();
    scores=[];totals=[];drawRank();
    toast(t("ลบคะแนนและประวัติการแข่งขันแล้ว","Scores and game history deleted"));break;
  case "chat":acceptLine(p.line);break;
  case "round":
    clearWait();round=p.round;choice=null;earned=null;deadline=performance.now()+p.left;
    drawGame();
    if(!admin||mobile.matches){$("compose")?.blur();selectTab("game")}
    break;
  case "progress":
    if(round&&p.round===round.id&&!round.closed){round.count=p.count;if($("count"))$("count").textContent=p.count}
    break;
  case "accepted":
    if(round&&round.id===p.round){clearWait();choice=p.choice;drawGame()}
    break;
  case "result":
    clearWait();setMatch(p);round={...p.round,correct:p.correct,votes:p.votes};
    earned=p.earned?.[me?.id]??null;scores=p.scores||[];totals=p.totals||[];
    if(displayOnly){drawProjection();break}
    drawGame();drawRank();
    if(tab!=="game"&&mobile.matches){$("game-tab").classList.add("notice");toast(t("ดูผลได้ที่แท็บเกม","Results are in the Game tab"))}
    break;
  case "dismiss":
    clearWait();round=null;choice=null;earned=null;match.phase="";
    if(displayOnly){drawProjection();break}
    drawGame();
    if(!admin)selectTab("chat");
    break;
  case "error":
    clearWait();sending="";statusBar();
    if($("older"))$("older").disabled=false;
    if(me)drawGame();
    if(!ready&&p.code==="save"){clearTimeout(syncTimer);syncTimer=setTimeout(requestState,3000)}
    toast(({
      active_game:t("จบเกมหรือปิดรับคำตอบก่อนล้างคะแนน","Finish the game or close answers before clearing scores."),
      pass:t("รหัสไม่ตรงกับห้องนี้","Code does not match this room"),
      online:t("ปิดแท็บเดิมก่อนใช้รหัสนี้","Close the original tab first"),
      paused:t("ผู้จัดพักเกมอยู่","Game paused"),
      out:t("คุณตกรอบแล้ว","You're out of this game"),
      muted:t("คุณถูกพักแชท","Chat muted"),
      taken:t("ชื่อนี้มีผู้เล่นแล้ว ถ้าเป็นคุณ ให้ใช้รหัสกลับเข้าเล่น","Name taken. If this is you, rejoin with your code."),
      profile:t("ใส่ชื่อเล่น 1–24 ตัวอักษร","Choose a name of 1–24 characters."),
      full:t("ห้องเต็มแล้ว","Room full."),
      slow:t("ส่งข้อความช้าลงอีกนิด","Please slow down."),
      message:t("พิมพ์ข้อความไม่เกิน 350 ตัวอักษร","Use up to 350 characters."),
      save:t("บันทึกไม่ได้ ตรวจการพักรับข้อมูลและพื้นที่ว่าง แล้วลองอีกครั้ง","Could not save. Check Freeze and storage, then retry."),
      busy:t("ยังมีคำถามที่เปิดอยู่","A question is already open."),
      late:t("หมดเวลาตอบแล้ว","Time is up."),
      question:t("ตรวจคำถามและตัวเลือกอีกครั้ง","Check question and choices.")
    })[p.code]||t("ทำรายการไม่สำเร็จ ลองอีกครั้ง","Action failed. Try again."));
  }
}
function stopView(reason){
  stopped=true;ready=false;connected=false;clearTimeout(stageClock);
  if(reason!=="stopped"||admin||displayOnly)myCode="";
  blocked=[];match={};document.body.classList.remove("display");
  clearTimeout(timer);clearTimeout(syncTimer);clearTimeout(toastID);clearWait();
  $("toast").hidden=true;document.body.append($("toast"));
  if($("modal").open)$("modal").close();
  $("modal").replaceChildren();
  rt.disconnect();
  lines=[];previousLines=[];pages=[];totals=[];me=null;scores=[];round=null;choice=null;draft="";sending="";joinName="";
  closedReason=reason;
  header();
  drawEnding(reason);
}
function drawClosed(){
  clearTimeout(timer);clearTimeout(stageClock);
  document.body.classList.remove("display");
  $("main").className="entry";
  $("main").innerHTML=`<section class="ending">${avatar(15)}<h2>${t("ผู้จัดยุติห้องแล้ว","The host ended this room")}</h2>
    <p>${t("ลบแชทแล้ว คะแนนสะสมยังอยู่","Chat has been cleared. Scores are still saved.")}</p>
    ${admin?`<button class="primary" id="reopen-room">${t("เปิดห้องอีกครั้ง","Reopen room")}</button><button id="history" class="link">${t("จัดการคะแนน","Manage scores")}</button>`:`<button class="secondary" id="retry-room">${t("ตรวจว่าห้องเปิดหรือยัง","Check room status")}</button>${myCode?`<button class="link" id="personal-code">${t("ดูรหัสกลับเข้าเล่น","View player code")}</button>`:""}`}</section>`;
  if(admin){
    $("reopen-room").onclick=()=>cmd("reopen_room");
    $("history").onclick=()=>Control.history();
  }else{
    $("retry-room").onclick=requestState;
    if($("personal-code"))$("personal-code").onclick=()=>passPanel();
  }
}
function drawEnding(reason){
  $("main").className="entry";
  const version=reason==="version";
  const expired=reason==="expired";
  $("main").innerHTML=`<section class="ending">${avatar(15)}<h2>${version?t("ตรวจรุ่นของโฮสต์","Check the host version"):expired?t("เซสชันสิ้นสุดแล้ว","Session ended"):t("หยุดโฮสต์แล้ว","Hosting stopped")}</h2>
    <p>${version?t("Live Room 3.1 ต้องใช้ HostNow 0.16.0 ขึ้นไป หากใช้รุ่นนี้อยู่แล้วให้ลองเชื่อมใหม่","Live Room 3.1 requires HostNow 0.16.0 or newer. If already installed, reconnect."):expired?t("สแกน QR ล่าสุดเพื่อเข้าห้องอีกครั้ง","Scan the latest QR to rejoin."):t("โฮสต์เก็บแชทและคะแนนไว้แล้ว เมื่อเปิดอีกครั้งให้สแกน QR ล่าสุดและใช้รหัสกลับเข้าเล่น","Chat and scores stay on the host. Scan the new QR and use your player code when hosting resumes.")}</p>
    ${myCode?`<button class="secondary" id="save-pass">${t("เก็บรหัสกลับเข้าเล่น","Save player code")}</button>`:""}
    ${version?`<button class="secondary" id="reload">${t("ลองอีกครั้ง","Retry")}</button>`:""}</section>`;
  if($("save-pass"))$("save-pass").onclick=passPanel;
  if($("reload"))$("reload").onclick=()=>location.reload();
}
function start(){
  header();
  rt.on("live_room",receive);
  rt.onPresence(n=>{online=n;statusBar()});
  rt.onError(code=>{
    if($("older"))$("older").disabled=false;
    if(!ready&&code==="forbidden_event")return stopView("version");
    clearWait();sending="";statusBar();
    if(me)drawGame();
    toast(t("ส่งไม่สำเร็จ โปรดลองอีกครั้ง","Unable to send. Try again."));
  });
  rt.onStatus(({state,code})=>{
    if(stopped)return;
    connected=state==="connected";
    ready=false;
    clearTimeout(syncTimer);
    if(connected)requestState();
    if(state==="closed"){stopView(code===4001?"expired":"stopped");return}
    if(state==="reconnecting"){
      if(displayOnly){$("main").replaceChildren();clearTimeout(stageClock)}
      // An unreachable host may already have stopped. Discard transcripts
      // now and request a fresh snapshot only on reconnection.
      lines=[];previousLines=[];pages=[];
      $("messages")?.replaceChildren();
      clearWait();
      if(me)drawGame();
    }
    statusBar();
  });
  window.addEventListener("pagehide",()=>{lines=[];pages=[];previousLines=[];$("messages")?.replaceChildren()});
  HostNow.session().then(info=>{
    session=info;admin=info.role==="GM";header();rt.connect();
  }).catch(()=>stopView("expired"));
}
start();
