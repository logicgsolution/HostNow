"use strict";
// Shared room controls. Projection uses a guest subscription with no chat feed.
const displayOnly=new URLSearchParams(location.search).get("view")==="screen";
let match={},myCode="",isReady=false,isMuted=false,blocked=[],stageClock,transitionAt=0;
const winnerOrder=(a,b)=>b.points-a.points||b.correct-a.correct||a.name.localeCompare(b.name);
const modes=()=>({classic:t("คลาสสิก","Classic"),speed:t("ตอบไว 5 วิ","5s sprint"),survival:t("แพ้คัดออก","Survival"),team:t("แข่งเป็นทีม","Teams")});
const mine=()=>scores.find(p=>p.id===me?.id);
const teamName=id=>id===1?t("ทีมทะเล","Ocean"):t("ทีมตะวัน","Sun");
function cmd(op,data={}){
 if(!waiting)send(op,{match:match.id||"",round:round?.id||"",...data},true);
}
function setMatch(p){
 if(!p.match)return;
 if(match.id!==p.match.id)isReady=false;
 match=p.match;transitionAt=performance.now()+(match.delay||0);
 document.body.dataset.theme=match.theme||"paper";
}
function rules(){
 if(!match.id)return "";
 const labels=[modes()[match.mode],match.mode==="team"&&me?.team&&teamName(me.team),match.no_speed?t("ไม่จับโบนัสเวลา","No time bonus"):t("เร็ว +50","Speed +50"),match.streak&&t("ถูกติดกัน +5 ถึง +25","Streak +5 to +25")];
 return labels.filter(Boolean).map(esc).join(" · ");
}
function podium(){
 const top=[...scores].sort(winnerOrder).slice(0,3);
 let position=0;
 return `<div class="podium">${top.map((p,i)=>{
   if(!i||p.points!==top[i-1].points||p.correct!==top[i-1].correct)position=i+1;
   return `<div>${avatar(p.avatar)}<b>${esc(p.name)}</b><small>#${position} · ${p.points}</small></div>`;
 }).join("")}</div>`;
}
function teamScores(){
 if(match.mode!=="team")return "";
 return `<div class="teams">${[1,2].map(n=>`<b>${teamName(n)} · ${scores.filter(x=>x.team===n).reduce((sum,u)=>sum+u.points,0)}</b>`).join("")}</div>`;
}
function summary(source=scores,all=false){
 const list=[...source].sort(winnerOrder),meIndex=list.findIndex(x=>x.id===me?.id);
 const gap=meIndex>0?list[meIndex-1].points-list[meIndex].points:0;
 const player=list[meIndex];
 if(all&&player){
   const pos=1+list.filter(v=>v.points>player.points||v.points===player.points&&v.correct>player.correct).length;
   const lead=list.slice(0,meIndex).reverse().find(v=>v.points>player.points);
   return `<p class="personal">${t("อันดับของคุณ","Your rank")} ${pos} / ${list.length}${lead?" · "+t("ตามอยู่ ","Gap ")+(lead.points-player.points)+t(" แต้ม"," pts"):""}</p>`;
 }
 return `${all?"":teamScores()}${player?`<p class="personal">${t("คุณ","You")} · ${player.points} ${t("แต้ม","pts")}${gap?` · ${t("ห่างอันดับก่อนหน้า","Gap to next")} ${gap}`:""}${player.streak?` · ${t("ถูกติดกัน","Streak")} ${player.streak}`:""}</p>`:""}`;
}
function stat(p){
 if(!p.attempts)return "";
 return `${t("ถูก","Correct")} ${p.correct}/${p.attempts} · ${Math.round(100*p.correct/p.attempts)}%${p.millis!=null?` · ${(p.millis/p.attempts/1000).toFixed(1)} ${t("วิ/ข้อ","s/answer")}`:""}${p.out?` · ${t("ตกรอบ","Out")}`:""}`;
}
function tickStage(){
 clearTimeout(stageClock);
 const clock=$("stage-clock");if(!clock)return;
 const remaining=Math.max(0,transitionAt-performance.now());
 clock.textContent=Math.ceil(remaining/1000);
 if(remaining>0)stageClock=setTimeout(tickStage,125);
}
function rosterHTML(){
 return (match.players||[]).map(p=>`<div class="player-status ${p.ready?"is-ready":""}">${avatar(p.avatar)}<bdi>${esc(p.name)}</bdi><small>${p.ready?icon("check",16)+t("พร้อม","Ready"):t("รอ","Waiting")}</small></div>`).join("");
}
function stageHTML(){
 const final=match.phase==="final",start=match.phase==="countdown";
 const title=final?t("ผลการแข่งขัน","Final results"):start?t("เตรียมตัว","Get ready"):t("ห้องรอ","Lobby");
 return `<div class="stage ${final?"results":""}"><div class="stage-label">${icon(final?"trophy":"bolt")} ${title}</div>
 <h3>${esc(match.title)}</h3>
 <p>${match.total} ${t("ข้อ",match.total===1?"question":"questions")} · ${rules()}</p>
 ${final?`${teamScores()}${scores.length?podium():`<p>${t("ไม่มีผู้ทำคะแนน","No scored answers")}</p>`}`:
 start?'<strong id="stage-clock"></strong>':`<div id="roster">${rosterHTML()}</div><strong class="ready-total"><span id="ready-count">${match.ready||0}</span> ${t("คนพร้อม","ready")}</strong>`}
 ${displayOnly?"":admin?`<div class="stage-actions">${start?"":final?`<button class="primary" id="again">${t("เล่นอีกครั้ง","Play again")}</button>`:`<button class="primary" id="begin">${t("เริ่มเกม","Start game")} ${icon("arrow",16)}</button>`}
 ${!start?`<button class="link" id="leave-game">${t("กลับห้องแชท","Back to room")}</button>`:""}</div>`:final?`<button class="secondary" id="report">${t("ดูคะแนนทั้งหมด","View all scores")}</button>`:start?"":`<button id="ready-btn" class="primary" aria-pressed="${isReady}">${isReady?icon("check")+t("พร้อมแล้ว","Ready"):t("ฉันพร้อม","I'm ready")}</button>`}
 </div>`;
}
function bindStage(){
 const on=(id,fn)=>{if($(id))$(id).onclick=fn};
 on("begin",()=>cmd("begin"));on("again",()=>cmd("replay"));on("leave-game",()=>cmd("leave_game"));
 on("ready-btn",()=>cmd("ready",{flag:!isReady}));
 on("report",()=>{selectTab("rank");$("rank").scrollIntoView({block:"nearest"})});
 tickStage();
}
function decorateRound(){
 const el=$("game").querySelector(".activity");if(!el||!round)return;
 if(match.id)el.insertAdjacentHTML("afterbegin",`<div class="set-title">${esc(match.title)} · ${match.index+1}/${match.total}${match.mode==="team"&&me.team?" · "+teamName(me.team):""}</div>`);
 if(round.double)el.querySelector(".activity-top b").textContent=t("ข้อลับ · แต้มสองเท่า","Mystery · Double points");
 if(!admin&&round.closed&&!round.poll&&choice!==null){
 const feedback=el.querySelector(".outcome");
 if(feedback){feedback.classList.add(choice===round.correct?"right":"miss");feedback.insertAdjacentHTML("afterbegin",avatar(me.avatar))}
 }
 if(!round.closed&&(round.paused||mine()?.out)){
  el.querySelectorAll("[data-answer]").forEach(x=>x.disabled=true);
  const note=el.querySelector(".status-note");if(note)note.remove();
  el.querySelector(".answers").insertAdjacentHTML("afterend",`<p class="paused-note">${round.paused?t("พักเกมอยู่ เวลาหยุดแล้ว","Paused · Clock stopped"):t("ตกรอบแล้ว อยู่เชียร์เพื่อนต่อได้","You're out. Stay to cheer!")}</p>`);
 }
 if(!admin)return;
 const finish=$("finish");
 if(!round.closed){
  finish.insertAdjacentHTML("beforebegin",`<button id="pause" class="link">${round.paused?t("เล่นต่อ","Resume"):t("พักเกม","Pause")}</button>`);
  $("pause").onclick=()=>cmd(round.paused?"resume":"pause");
 }else if(match.id){
  const last=match.index+1===match.total;
  finish.textContent=last?t("สรุปผล","Show results"):t("ข้อถัดไป","Next question");
  finish.onclick=()=>cmd("advance");
  el.insertAdjacentHTML("beforeend",`<div class="advanced"><button class="link" id="hold">${match.auto?t("หยุดอัตโนมัติ","Hold")+' <span id="stage-clock"></span>':t("เล่นอัตโนมัติ","Auto play")}</button>${!last?`<button class="link" id="end-game">${t("จบเกม","End game")}</button>`:""}</div>`);
  $("hold").onclick=()=>cmd("hold");
  if($("end-game"))$("end-game").onclick=()=>{$("end-game").textContent=t("ยืนยันจบเกม","Confirm end");$("end-game").onclick=()=>cmd("end_game")};
  tickStage();
 }
}
function drawProjection(){
 document.body.classList.add("display");
 clearTimeout(timer);clearTimeout(stageClock);
 const q=round,done=q?.closed,board=match.id?scores:totals;
 $("main").className="screen";
 const card=q?`<section class="board">
 <div class="board-top"><span>${q.poll?t("โหวต","Poll"):q.double?t("แต้มสองเท่า","Double points"):t("ตอบคำถาม","Quiz")} · ${match.id?(match.index+1)+" / "+match.total:"Live Room"}</span>
 <b>${done?t("ผล","Results"):q.paused?t("พักเกม","Paused"):'<span id="seconds"></span>'}</b></div>
 <div class="track"><i id="timer"></i></div>
 <h1>${esc(q.question)}</h1>
 <div class="board-options">${q.choices.map((v,i)=>`<div class="${done&&q.correct===i?"win":""}"><b>${"ABCD"[i]}</b><span>${esc(v)}</span>${done?`<small>${q.correct===i?"✓ ":""}${q.count?Math.round(100*q.votes[i]/q.count):0}%</small>`:""}</div>`).join("")}</div>
 <p><span id="count">${q.count}</span> ${t("คำตอบ","responses")}</p></section>`:
 match.id?stageHTML():`<section class="screen-idle">${avatar(0)}<h1>Live Room</h1><p>${t("เข้าห้องจาก QR ของผู้จัด แล้วรอคำถามแรก","Join with the host’s QR and wait for the first question.")}</p></section>`;
 $("main").innerHTML=`<div class="screen-content">${card}</div><section class="board-scores"><h2>${icon("trophy",28)} ${match.id?t("อันดับ","Leaders"):t("คะแนนสะสม","All time")}</h2>${teamScores()}${board.length?rankRows([...board].sort(winnerOrder).slice(0,6)):`<p>${t("เริ่มจัดอันดับเมื่อจบข้อแรก","Scores appear after the first quiz")}</p>`}</section>`;
 if(!q?.paused)updateTimer();tickStage();
}
function panel(title,html){
 const modal=$("modal");
 if(modal.open)return;
 modal.innerHTML=`<div class="panelhead"><h2>${title}</h2><button id="panel-close" aria-label="${t("ปิด","Close")}">${icon("close")}</button></div><div class="pass-panel">${html}</div>`;
 modal.onclose=()=>{if($("toast"))document.body.append($("toast"));modal.replaceChildren()};
 modal.oncancel=null;modal.showModal();$("panel-close").onclick=()=>modal.close();
}
function returnPanel(){
 panel(t("กลับเข้าแข่งขัน","Rejoin"),`<p>${t("ใส่รหัส 12 ตัวเพื่อใช้ชื่อเดิมและสะสมคะแนนต่อ","Enter your 12-character code to keep your name and build on your score.")}</p><form id="claim"><input id="code" maxlength="16" autocomplete="off" placeholder="XXXX-XXXX-XXXX" aria-label="${t("รหัสส่วนตัว","Player code")}" required><button class="primary">${t("กลับเข้าห้อง","Rejoin room")}</button></form>`);
 $("claim").onsubmit=e=>{e.preventDefault();send("return",{code:$("code").value.trim()},true)};
}
function passPanel(){
 panel(t("รหัสกลับเข้าเล่น","Player code"),`${me?avatar(me.avatar):""}<h3>${esc(me?.name)}</h3><strong class="code" dir="ltr">${esc(myCode.match(/.{1,4}/g)?.join("-"))}</strong><button class="secondary" id="copy-code">${t("คัดลอกรหัส","Copy code")}</button><p>${t("จดรหัสนี้ไว้เป็นความลับ เพื่อสะสมคะแนนต่อแม้เปิดโฮสต์ใหม่ ให้ปิดแท็บเก่า สแกน QR ล่าสุด แล้วเลือก มีรหัสกลับเข้าเล่น","Save this code privately to keep scoring after a restart. Close old tabs, scan the latest QR and choose Rejoin with code.")}</p>`);
 $("copy-code").onclick=async()=>{
   const code=document.querySelector(".code"),value=code.textContent;
   try{
     await navigator.clipboard.writeText(value);
     toast(t("คัดลอกรหัสแล้ว เก็บไว้เป็นส่วนตัว","Code copied. Keep it private."));
   }catch{
     if(!code.isConnected)return;
     const range=document.createRange();range.selectNodeContents(code);
     const sel=window.getSelection();sel.removeAllRanges();sel.addRange(range);
     if(document.execCommand("copy"))toast(t("คัดลอกรหัสแล้ว","Code copied"));
     else toast(t("แตะรหัสค้างไว้แล้วเลือกคัดลอก","Press and hold the code to copy it."));
   }
 };
}
function moderation(user,seq){
 const muted=blocked.some(p=>p.id===user.id);
 const host=user.id==="host";
 panel(t("ดูแลแชท","Manage chat"),`<h3>${host?t("ผู้ดูแลห้อง","Room host"):esc(user.name)}</h3>
   ${host?"":`<button class="secondary" id="mute">${muted?t("เปิดแชทให้คนนี้","Unmute"):t("ปิดแชทคนนี้","Mute player")}</button>`}
   <button class="secondary danger" id="remove">${t("ลบข้อความ","Delete message")}</button>`);
 $("remove").onclick=()=>{send("remove",{seq});$("modal").close()};
 if($("mute"))$("mute").onclick=()=>{send("mute",{target:user.id,flag:!muted});$("modal").close()};
}
const reactions=["❤️","😂","🔥","👏"];
function wireChat(){
 if(admin){
  $("who").onclick=()=>Control.manage();
  $("messages").onclick=e=>{
   const b=e.target.closest("[data-manage]");if(!b)return;
   const line=(pages.length?previousLines:lines).find(l=>l.seq===Number(b.dataset.manage));if(line)moderation(line.user,line.seq);
  };
 }else{
  $("who").onclick=passPanel;
  $("react").onclick=()=>{$("reactions").hidden=!$("reactions").hidden};
  $("reactions").onclick=e=>{const b=e.target.closest("button");if(b){send("react",{face:Number(b.dataset.faceReaction)});$("reactions").hidden=true}};
 }
}
function socialEvent(p){
 switch(p.op){
 case "remove":
  lines=lines.filter(l=>l.seq!==p.seq);
  previousLines=previousLines.filter(l=>l.seq!==p.seq);
  document.querySelector('[data-line="'+Number(p.seq)+'"]')?.remove();
  if(!lines.length&&older)requestState();
  else if(!lines.length||pages.length&&!previousLines.length)paintLog();
  break;
 case "mute":
  if(me.id===p.target){isMuted=p.value;statusBar();toast(isMuted?t("ผู้จัดพักการส่งข้อความของคุณ","The host muted your chat"):t("ส่งข้อความได้แล้ว","You can chat again"))}
  if(admin){
   blocked=blocked.filter(u=>u.id!==p.target);
   if(p.value){const who=p.user||lines.find(l=>l.user.id===p.target)?.user;if(who)blocked.push(who)}
  }break;
 case "reaction":{
  const e=document.createElement("div");e.className="reaction";
  e.textContent=p.user.name+"  "+reactions[p.face];
  const stack=$("reaction-stack");
  if(stack){if(stack.children.length>=3)stack.firstChild.remove();stack.append(e);setTimeout(()=>e.remove(),1900)}
  break;
 }
 }
}
