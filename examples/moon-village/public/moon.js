"use strict";
const $=id=>document.getElementById(id);
const esc=x=>String(x??"").replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
const rt=HostNow.rt;
let state,connected=false,expiry=0,avatarID=Math.floor(Math.random()*12),nickname="",custom=false;
let recipe=suggested(6),seconds=60,recipes=[],initialized=false,coverTimer,noticeTimer;
let saving=false,decksLoaded=false;
let action="",target=0,second=0;
const seat=id=>state.seats.find(p=>p.id===id);
const person=id=>esc(seat(id)?.name||"");
function notify(msg){
 const n=$("notice");clearTimeout(noticeTimer);
 ($("panel").open?$("panel"):document.body).append(n);n.textContent=msg;n.hidden=false;
 noticeTimer=setTimeout(()=>n.hidden=true,3200);
}
function hide(){
 clearTimeout(coverTimer);
 const d=$("panel");
 document.body.append($("notice"));
 if(d.open)d.close();
 d.replaceChildren();d.className="";
}
function modal(title,content,kind=""){
 const d=$("panel");hide();d.className=kind;
 d.innerHTML=`<div class="modal-top"><h2 id="panel-title">${title}</h2><button class="square" aria-label="${t("ปิด","Close")}" data-do="close" id="dismiss">${icon("x")}</button></div><div class="inside">${content}</div>`;
 d.showModal();d.scrollTop=0;
 if(kind==="secret")coverTimer=setTimeout(hide,22000);
}
$("panel").onclose=()=>{if(!$("panel").open)hide()};
function cover(){
 if($("panel").classList.contains("secret"))hide();
}
window.addEventListener("blur",cover);
window.addEventListener("pagehide",cover);
document.addEventListener("visibilitychange",()=>{if(document.hidden)cover();else if(connected)rt.emit("moon",{op:"sync"})});
function ask(title,text,yes,confirm,red=false){
 modal(title,`<p>${text}</p><div class="pair"><button data-do="close">${t("ยกเลิก","Cancel")}</button><button class="${red?"danger":"gold"}" id="confirm">${yes}</button></div>`);
 $("confirm").onclick=()=>{hide();confirm()};
}
function send(op,fields={}){
 if(!connected||!rt.emit("moon",{op,turn:state.turn,...fields})){
  notify(t("กำลังเชื่อมต่ออีกครั้ง","Waiting to reconnect"));return false
 }
 return true;
}
function drawHeader(){
 document.documentElement.lang=english?"en":"th";
 $("top").innerHTML=`<div class="bar"><div class="wordmark">${emblem()}<strong>Moon Village</strong>${state?.admin?`<span class="tag">${t("ผู้จัด","Host")}</span>`:""}</div><button data-do="guide" class="plain" id="guide" aria-label="${t("คู่มือ","Guide")}">${icon("book")}<span>${t("คู่มือ","Guide")}</span></button><button data-do="lang" id="lang">${t("EN","ไทย")}</button></div>`;
}
function hero(title,description,eyebrow){
 return `<section class="hero">${scene()}<div><small>${eyebrow}</small><h1>${title}</h1><p>${description}</p></div></section>`;
}
function badge(){
 return (state.mode==="auto"?"Auto":"Classic")+" &nbsp; · &nbsp; "+t("รอบที่ ","Round ")+state.round;
}
function guide(){
 const catalog=roles();
 modal(t("คู่มือประจำหมู่บ้าน","Village handbook"),`<div class="guide">
 <h3>${t("คุยกันในวง","Talking at the table")}</h3><p>${t("คุยกันต่อหน้าหรือใช้สายกลุ่มของคุณเอง เกมไม่มีแชทหรือเสียงในตัว คว่ำไพ่ก่อนคุยและอย่าแชร์หน้าจอส่วนตัว","Talk in person or use your own group call. There is no built-in chat or voice. Hide your card before discussing and keep private screens off the call.")}</p>
 <h3>${t("ไพ่ส่วนตัว","Private cards")}</h3><p>${t("เลือกไพ่ได้ถึง 48 ใบ แจกคนละใบ ไพ่ส่วนเกินจะไม่ถูกเปิด ชุดที่แจกจะมีหมาป่าหรือจ่าฝูงอย่างน้อยหนึ่งตัว ฝ่ายหมาป่ารวมสมุนจะน้อยกว่าครึ่งวง ผู้เล่นดูได้เฉพาะไพ่ของตัวเองแม้เกมจบ เฉพาะผู้จัดที่ไม่ลงเล่นจึงดูผังได้","Use up to 48 cards. Each player draws one. Spare cards stay hidden. Each deal includes a wolf or alpha. The pack including the minion starts below half. Only a non-playing organizer can see the role map, even at the end.")}</p>
 <h3>Classic</h3><p>${t("ผู้ดำเนินเกมไม่รับไพ่ กดดูผังบทบาท เรียกแต่ละฝ่ายตอนกลางคืน ให้ผู้เล่นคุยและโหวตกันเอง แล้วทำเครื่องหมายคนที่ออกจากเกม","The narrator has no card. Open the role map, call each role, guide the in-person debate and vote, then mark eliminated players.")}</p>
 <h3>Auto</h3><p>${t("ผู้จัดนั่งเล่นได้ ทุกคนเปิดดูไพ่และเลือกการกระทำลับพร้อมกันตอนกลางคืน ยืนยันได้ครั้งเดียว ถ้าหมดเวลาถือว่าผ่าน ระบบเปิดผลตอนเช้า ให้คุยกัน แล้วโหวต 30 วินาที เสียงสูงสุดเสมอกันไม่มีใครออก","The host may play. Peek at your card. Everyone locks in one private decision at night. A timeout counts as a pass. Discuss the dawn report and vote for 30 seconds. Tied votes eliminate no one.")}</p>
 <p>${advice("town")} ${advice("pack")} ${t("ถ้าไม่มีผู้รอดหรือผ่านการโหวตวันที่ 20 แล้วยังไม่รู้ผล ให้เสมอ","No survivors or no winner after day 20 means a draw.")}</p>
 <p>${t("หากหลุดให้กลับด้วยเบราว์เซอร์และเซสชันเดิม การหยุดโฮสต์ทำให้เกมปัจจุบันจบลง","Reconnect with the same browser session. Stopping the host ends the current game.")}</p>
 <h3>${t("บทบาททั้งหมด","All roles")}</h3>
 ${Object.entries(catalog).map(([r,o])=>`<div class="guide-row">${seal(r)}<div><b>${o.name}</b><small>${teams()[o.team]}${state?.counts?" · ×"+(state.counts[r]||0):""}</small><p>${o.text}</p></div></div>`).join("")}</div>`,"guide-panel");
}
function roleCard(r,privateCard=false){
 const role=roles()[r],me=state.me;
 let info="";
 if(privateCard&&state.mode==="auto"){
  if(me.packSize!=null)info+=`<p>${t("หมาป่าที่ยังอยู่","Living wolves")} · <b>${me.packSize}</b></p>`;
  if(me.bonded)info+=`<p>${t("คุณถูกจับคู่แล้ว","You have been linked.")}</p>`;
  if(me.trace!=null)info+=`<p>${t("คู่ที่ตรวจล่าสุด","Last pair checked")} · <b>${me.trace?t("พบร่องรอยหมาป่า","Wolf trace found"):t("ไม่พบร่องรอยหมาป่า","No wolf trace")}</b></p>`;
 }
 modal(privateCard?t("ไพ่ของคุณ","Your card")+" · #"+me.card:t("รายละเอียดไพ่","Role details"),`<div class="face ${role.team}">${seal(r)}<small>${teams()[role.team]}</small><h1>${role.name}</h1><p>${role.text}</p><div class="intel">${info}</div><p class="goal">${advice(role.team)}</p></div>
 <button class="gold wide" id="hide-card" data-do="close">${icon(privateCard?"lock":"check")}${privateCard?t("คว่ำไพ่","Hide card"):t("เข้าใจแล้ว","Got it")}</button>`,privateCard?"secret":"");
}
function registration(){
 return `<form id="entry" class="entry"><label for="nickname">${t("ชื่อที่ใช้ในเกม","Player name")}</label>
 <input id="nickname" required maxlength="20" autocomplete="off" placeholder="${t("พิมพ์ชื่อของคุณ","Enter your name")}" value="${esc(nickname)}">
 <h3>${t("เลือกหน้ากาก","Choose a mask")}</h3><div class="avatars">${Array.from({length:12},(_,i)=>`<button type="button" data-avatar="${i}" aria-label="${t("หน้ากาก","Mask")} ${i+1}" aria-pressed="${i===avatarID}">${avatar(i)}</button>`).join("")}</div>
 <button class="gold wide" id="join" type="submit">${t("เข้าร่วมวง","Take a seat")}${icon("arrow")}</button></form>`;
}
function lineup(){
 const lobby=state.phase==="lobby";
 return `<section class="box lineup"><div class="section-title"><h3>${icon("people")}${t("ผู้เล่น","Players")}</h3><span class="badge">${lobby?state.seats.length:state.seats.filter(p=>p.alive).length} / ${lobby?24:state.seats.length}</span></div>
 ${state.seats.length?`<div class="roster">${state.seats.map(p=>`<div class="person ${p.alive?"":"out"}">${avatar(p.avatar)}<div class="who"><b>${esc(p.name)}${p.id===state.me?.id?` <small>${t("(คุณ)","(you)")}</small>`:""}</b>
 <small>${!p.alive?t("ออกจากเกม","Out"):!p.online?t("ออฟไลน์","Offline"):t("อยู่ในวง","At the table")}</small></div>
 ${lobby&&state.admin&&p.id!==state.me?.id?`<button class="square muted" data-kick="${p.id}" aria-label="${t("นำออก","Remove")} ${esc(p.name)}">${icon("x")}</button>`:`<i class="dot ${p.online&&p.alive?"on":""}"></i>`}</div>`).join("")}</div>`:`<div class="empty">${icon("people")}<b>${t("รอเพื่อนเข้าร่วม","Waiting for friends")}</b><p>${t("แชร์ QR จากหน้าโฮสต์ให้เพื่อนสแกน แล้วชื่อจะปรากฏตรงนี้","Share the host QR. Friends will appear here after joining.")}</p></div>`}
 ${lobby&&state.me?`<button class="plain wide" data-do="leave">${t("ลุกจากวง","Leave seat")}</button>`:""}</section>`;
}
function guestLobby(){
 if(!state.me)return `<div class="join-page box">${hero(t("คืนนี้ คุณคือใคร","Who are you tonight?"),t("ตั้งชื่อแล้วเลือกหน้ากากเพื่อเข้าร่วมวง","Choose a name and a mask to join the table."),badge())}${registration()}</div>`;
 return `<div class="narrow">${hero(t("เข้าวงแล้ว","You’re seated"),t("รอผู้จัดสับไพ่ พอไพ่พร้อมให้เลือกใบที่ชอบ","When the deck appears, pick a card."),badge())}${lineup()}</div>`;
}
function modePanel(){
 const auto=state.mode==="auto";
 return `<section class="box setup"><div class="section-title"><h3>${t("วิธีเล่น","Play mode")}</h3></div>
 <div class="tabs"><button data-mode="classic" id="classic" aria-pressed="${!auto}">Classic</button><button data-mode="auto" id="auto" aria-pressed="${auto}">Auto</button></div>
 <p>${auto?t("ระบบจับเวลาและตัดสินผล คุณเล่นด้วยได้โดยเห็นแค่ไพ่ตัวเอง","The host runs each phase. You can play with your own hidden card."):t("คุณเป็นผู้ดำเนินเกม เห็นผังบทบาทและคุมวงเอง โดยไม่รับไพ่","You narrate, see the role map and lead the table without a card.")}</p>
 ${auto?`<label class="duration">${t("กลางคืนและช่วงคุย","Night & discussion")}<select id="seconds">${[30,60,90,120].map(n=>`<option value="${n}" ${n===seconds?"selected":""}>${n} ${t("วิ","sec")}</option>`).join("")}</select></label>
 ${!state.me?`<button id="host-join" data-do="sit" class="wide">${icon("plus")} ${t("ร่วมเป็นผู้เล่น","Join as player")}</button>`:`<p class="in-seat">${avatar(seat(state.me.id).avatar)} ${person(state.me.id)} · ${t("ร่วมเล่นแล้ว","Playing")}</p>`}`:""}</section>`;
}
function deckStatus(){
 const n=state.seats.length,sum=count(recipe),wolves=(recipe.wolf||0)+(recipe.alpha||0);
 if(n<4)return t("รอผู้เล่นอีก "+(4-n)+" คน","Waiting for "+(4-n)+" more");
 if(state.seats.some(p=>!p.online))return t("มีผู้เล่นออฟไลน์ รอหรือนำออกก่อน","Wait for offline players or remove their seats");
 if(sum<n)return t("เพิ่มอีก "+(n-sum)+" ใบ","Add "+(n-sum)+" cards");
 if(sum>48)return t("ใช้ไพ่ได้ไม่เกิน 48 ใบ","Use up to 48 cards");
 if(!wolves)return t("ต้องมีหมาป่าหรือจ่าฝูง","Include a wolf or alpha");
 if(sum-wolves-(recipe.minion||0)<Math.floor(n/2)+1)return t("เพิ่มไพ่นอกฝ่ายหมาป่าให้เกินครึ่งวง","Add more non-pack cards for a majority");
 return "";
}
function deckBody(){
 const byRole=roles(),n=state.seats.length,total=count(recipe),issue=deckStatus();
 return `<div class="section-title"><h2>${t("จัดสำรับ","Build the deck")}</h2><div class="tools">
 <button class="compact" data-do="decks" id="saved" ${saving?"disabled":""}>${icon("cards")}${t("สำรับของฉัน","My decks")} <span id="deck-count">${decksLoaded?recipes.length:"…"}</span></button>
 <button class="compact" data-do="save" id="save" ${total&&!saving?"":"disabled"}>${icon("save")}${t("บันทึก","Save")}</button></div></div>
 <div class="suggest"><button id="suggest" data-do="suggest" class="link">${icon("redo")}${t("จัดให้พอดี","Auto-fit")}</button>
 <small>${t("แนะนำหมาป่า ","Suggested wolves · ")}${suggested(n||6).wolf} ${t("ตัว","")} · ${t("มีไพ่เกินได้ สูงสุด 48 ใบ","Up to 48 cards, extras allowed")}</small></div>
 <div class="catalog">${Object.entries(byRole).map(([r,v])=>{
 const qty=recipe[r]||0,max=["wolf","villager"].includes(r)?48:1;
 return `<div class="role-row ${qty?"active":""}" data-role="${r}">
 <button data-info="${r}" class="role-title">${seal(r)}<span>${v.name}<small>${teams()[v.team]}</small></span></button>
 <div class="step"><button aria-label="${t("ลด","Remove")} ${v.name}" data-step="-1" ${!qty?"disabled":""}>${icon("minus")}</button><b>${qty}</b><button aria-label="${t("เพิ่ม","Add")} ${v.name}" data-step="1" ${qty>=max||total>=48?"disabled":""}>${icon("plus")}</button></div>
 </div>`}).join("")}</div>
 <div class="deal-bar"><div><b>${total} ${t("ใบ","cards")} · ${n} ${t("ผู้เล่น","players")}</b><small>${issue||(total>n?t("สุ่มแจก "+n+" ใบ · เก็บไว้ "+(total-n)+" ใบ","Deal "+n+" · Set aside "+(total-n)):t("ครบแล้ว พร้อมเริ่ม","Ready to play"))}</small></div>
 <button class="gold" id="deal" data-do="deal" ${issue?"disabled":""}>${icon("cards")}${t("สับและแจก","Shuffle & deal")}</button></div>`;
}
function lobby(){
 return `<div class="lobby"><div class="rail">${hero(t("หมู่บ้านคืนจันทร์","Moon Village"),t("ชวนเพื่อนสแกน QR แล้วเลือกไพ่เข้ากอง","Invite friends by QR, then build your deck."),badge())}${modePanel()}${lineup()}</div>
 <section class="box deck" id="deck">${deckBody()}</section></div>`;
}
let loadingDecks;
function fetchDecks(){
 if(!loadingDecks)loadingDecks=HostNow.store.all("decks").then(rows=>{
  recipes=rows;decksLoaded=true;
  if($("deck-count"))$("deck-count").textContent=rows.length;
  return true;
 }).catch(()=>{
  decksLoaded=false;
  if($("deck-count"))$("deck-count").textContent="…";
  notify(t("เปิดสำรับไม่ได้ ลองอีกครั้ง","Could not load decks. Try again."));
  return false;
 }).finally(()=>loadingDecks=null);
 return loadingDecks;
}
function listDecks(){
 if(!decksLoaded)return;
 modal(t("สำรับของฉัน","My decks"),`<div class="saved-list">${recipes.map((r,i)=>`<div><button data-recipe="${i}">${icon("cards")}<span>${esc(r.data.title)}<small>${count(r.data.cards)} ${t("ใบ","cards")} · ${Object.entries(roles()).filter(([id])=>r.data.cards[id]).map(([id,v])=>esc(v.name)+" ×"+Number(r.data.cards[id])).join(" · ")}</small></span></button>
 <button data-forget="${i}" aria-label="${t("ลบ","Delete")}" class="square">${icon("x")}</button></div>`).join("")||`<p>${t("กดบันทึกที่หน้าจัดสำรับเพื่อเก็บชุดที่ชอบไว้ใช้ครั้งหน้า","Save a deck in the editor to reuse it next time.")}</p>`}</div>`);
}
async function saveDeck(){
 if(saving||!count(recipe))return;
 const cards={...recipe};
 saving=true;$("save").disabled=true;$("saved").disabled=true;
 try{
  if(!await fetchDecks())return;
  const titles=new Set(recipes.map(r=>r.data.title.trim().toLowerCase()));
  let n=1;
  while(titles.has("สำรับ "+n)||titles.has("deck "+n))n++;
  const title=t("สำรับ ","Deck ")+n;
  await HostNow.store.set("decks",{title,cards});
  if(await fetchDecks())notify(t("บันทึกแล้ว","Saved")+" · "+title+" · "+count(cards)+" "+t("ใบ","cards"));
 }catch{notify(t("ยังบันทึกไม่ได้ ตรวจสถานะโฮสต์","Save failed. Check the host."))}
 finally{
  saving=false;
  if($("save"))$("save").disabled=!count(recipe);
  if($("saved"))$("saved").disabled=false;
 }
}
function drawGrid(){
 const canPick=state.me&&!state.me.card;
 return `<section class="box draw-grid"><div class="section-title"><h3>${canPick?t("แตะไพ่หนึ่งใบ","Choose one card"):t("กำลังแจกไพ่","Dealing")}</h3><span class="badge">${state.drawn} / ${state.players} ${t("คน","players")}</span></div>
 <div class="cards${state.pile.length>16?" large-pile":""}">${state.pile.map((used,i)=>{
 return `<button data-pick="${i+1}" aria-label="${t("ไพ่","Card")} ${i+1}" class="back ${used?"used":""}" ${used||!canPick?"disabled":""}>${used?icon("check"):emblem()}<span>${String(i+1).padStart(2,"0")}</span></button>`
 }).join("")}</div><p>${t("หมดเวลาแล้วระบบจะหยิบให้คนที่ยังไม่ได้ไพ่ ไพ่ส่วนเกินยังคงคว่ำไว้","Timeouts draw one card automatically. Spares stay face down.")}</p>
 ${state.admin?`<button data-do="fill" id="fill">${t("แจกให้คนที่ยังไม่ได้ไพ่","Finish dealing")}</button>`:""}</section>`;
}
function roleMap(rows=state.seats){
 const r=roles();
 return `<div class="map-list">${rows.map(p=>`<div class="map-row ${p.alive?"":"out"}">${seal(p.role)}<div class="who"><b>${esc(p.name)}</b><small>#${p.card} · ${r[p.role].name} · ${p.alive?t("ยังอยู่","In play"):t("ออกแล้ว","Out")}</small></div>
 ${state.phase==="classic"?`<button class="compact" data-mark="${p.id}">${p.alive?t("ให้ออก","Mark out"):t("คืนที่นั่ง","Revive")}</button>`:""}</div>`).join("")}</div>`;
}
function classic(){
 if(!state.canMap)return `<section class="box"><h3>${t("ฟังผู้ดำเนินเกม","Follow the narrator")}</h3><p>${state.me?.alive?t("คว่ำไพ่แล้วรอเรียกบทบาทของคุณ สนทนาและโหวตกับเพื่อนในวง","Hide your card. Wait for your role to be called. Debate and vote aloud."):t("คุณออกจากเกมแล้ว รับชมอย่างเงียบ ๆ","You’re out. Watch quietly.")}</p></section>`;
 return `<section class="box narrator"><h2>${t("โต๊ะผู้ดำเนินเกม","Narrator’s desk")}</h2>
 <button id="map" data-do="map" class="gold wide">${icon("eye")}${t("ดูผังบทบาทและจัดการผู้เล่น","View roles & manage players")}</button>
 <ol><li>${t("ให้ทุกคนหลับตา เรียกเฉพาะบทบาทที่แจกจริงตามลำดับ","Ask everyone to close their eyes. Call only roles in play.")}</li>
 <li>${["cupid","wolf","alpha","minion","seer","doctor","guard","witch","killer"].filter(r=>state.inPlay[r]).map(r=>roles()[r].name).join(" · ")}</li>
 <li>${t("ประกาศผลตอนเช้า เปิดวงสนทนา ลงคะแนน แล้วแตะชื่อในผังเพื่อปรับสถานะ","Announce the dawn report. Discuss and vote out loud. Update seats on the map.")}</li>
 <li>${t("ตรวจผู้ชนะ หรือเริ่มกลางคืนอีกครั้ง","Check victory or call the next night.")}</li></ol>
 <button id="finish" class="wide" data-do="finish">${t("ประกาศผล","Declare a result")}</button></section>`;
}
function targetButtons(){
 const available=state.me.options[action]||[];
 if(!available.length)return "";
 return `<div class="targets">${available.map(id=>`<button data-target="${id}" aria-pressed="${target===id||second===id}">${avatar(seat(id).avatar)}<span>${person(id)}</span>${target===id||second===id?icon("check"):""}</button>`).join("")}</div>`;
}
function updateChoice(){
 const m=state.me,opts=m.options;
 const choices=Object.keys(moves()).filter(k=>opts[k]),skipOnly=choices.length===1&&choices[0]==="skip";
 const actions=moves();
 $("choices").innerHTML=`<p>${skipOnly?t("คืนนี้ไม่มีพลังที่ต้องใช้ กดพร้อมแล้ววางมือถือลง","No power to use tonight. Tap ready and set down your phone."):state.phase==="night"?roles()[m.role].text:t("เลือกผู้เล่นหนึ่งคนหรือผ่าน","Select a player or pass.")}</p>
 ${skipOnly?"":`<div class="moves">${choices.map(k=>`<button data-action="${k}" aria-pressed="${k===action}">${actions[k]}</button>`).join("")}</div>`}
 ${targetButtons()}
 <button class="gold wide" id="lock" data-do="lock" ${!action||!["heal","skip"].includes(action)&&(!target||["see","link"].includes(action)&&!second)?"disabled":""}>${icon("check")}${skipOnly?t("พร้อม","Ready"):t("ยืนยัน","Lock in")+" · "+actions[action]}</button>
 <small>${t("ยืนยันแล้วเปลี่ยนไม่ได้ หมดเวลาถือว่าผ่าน","Final once submitted. Timeouts count as a pass.")}</small>`;
}
function chooseAction(){
 const opts=state.me.options;
 action=Object.keys(moves()).find(k=>k!=="skip"&&opts[k])||"skip";target=0;second=0;
 modal(state.phase==="night"?t("ตัดสินใจลับ","Night decision"):phases()[state.phase],'<div id="choices"></div>',"secret decisions");
 clearTimeout(coverTimer);
 $("panel-title").insertAdjacentHTML("afterend",`<span class="time mini-time">${icon("clock")}<b id="private-time"></b></span>`);
 tick();updateChoice();
}
function autoPlay(){
 const me=state.me,phase=state.phase,allowed=me&&Object.keys(me.options).length>0;
 let text=t("รอเพื่อนตัดสินใจ","Waiting for the table");
 if(phase==="discuss")text=t("คุยกันในวงก่อนลงคะแนน เมื่อหมดเวลาหน้าโหวตจะเปิดเอง","Discuss the clues together. Voting opens automatically.");
 else if(phase==="resolve")text=t("รอระบบสรุปผลรอบนี้","Waiting for the outcome.");
 else if(phase==="shot")text=t("รอนายพรานเลือกผู้เล่นคนสุดท้าย","Waiting for the hunter’s decision.");
 else if(phase==="night")text=t("ทุกคนตัดสินใจพร้อมกัน เก็บหน้าจอไว้เป็นความลับ","Everyone acts together. Keep your screen private.");
 else if(phase==="vote")text=t("ผู้เล่นที่ยังอยู่เลือกคนออกคนละหนึ่งเสียง เสมอกันจะไม่มีใครออก","Choose one player to leave the village. A tie spares everyone.");
 const fallen=state.fallen||[];
 const news=phase==="discuss"||phase==="night"&&state.day>1?
  `<div class="news">${fallen.length?t("ออกจากเกม","Eliminated")+" · "+fallen.map(person).join(", "):phase==="night"?t("การโหวตครั้งก่อนไม่มีใครออก","No one was voted out."):t("เมื่อคืนทุกคนรอด","Everyone survived the night.")}</div>`:"";
 return `<section class="box decision">${news}<h2>${phase==="night"?t("พร้อมแล้วคว่ำจอ","Place phones face down when ready"):phase==="vote"?t("ใครน่าสงสัยที่สุด","Who do you suspect?"):phase==="discuss"?t("รายงานยามเช้า","Dawn report"):t("รอสักครู่","One moment")}</h2><p>${text}</p>
 ${allowed?`<button id="action" data-do="act" class="gold wide">${icon("lock")}${phase==="vote"?t("เปิดคูหาโหวต","Cast your ballot"):t("ตัดสินใจลับ","Private decision")}</button>`:me?.done?`<div class="accepted">${icon("check")}${t("ยืนยันแล้ว","Decision locked")}</div>`:me&&!me.alive?`<small>${t("คุณออกจากเกมแล้ว รอดูผลอย่างเงียบ ๆ","You’re out. Watch quietly.")}</small>`:""}
 ${["night","vote"].includes(phase)?`<div class="progress"><progress max="${state.seats.filter(p=>p.alive).length}" value="${state.ready}"></progress><small>${state.ready} / ${state.seats.filter(p=>p.alive).length} ${t("พร้อม","ready")}</small></div>`:""}
 ${phase==="discuss"&&state.admin?`<button data-do="discussed" id="discussed" class="wide">${t("เริ่มโหวตตอนนี้","Start vote now")}</button>`:""}</section>`;
}
function game(){
 const p=state.phase,me=state.me,over=p==="over";
 if(!state.admin&&!me)return `<div class="narrow">${hero(t("เกมกำลังดำเนินอยู่","Game in progress"),t("รอรอบใหม่เพื่อเข้าร่วมวง","Join when the next lobby opens."),badge())}</div>`;
 const title=over?winners()[state.winner]:p==="draw"?t("ไพ่ในเงาจันทร์","Under the moon"):phases()[p];
 const heading=`<div class="round-head">${scene()}<div><small>${badge()}</small><h1>${title}${state.day&&!["shot","resolve"].includes(p)?" · "+state.day:""}</h1></div>${state.remaining!=null?`<div class="time">${icon("clock")}<b id="clock">–</b></div>`:""}</div>`;
 const peek=me?.role?`<button class="peek" data-do="peek" id="peek"><span class="back mini">${emblem()}</span><span><b>${person(me.id)} · ${t("ไพ่ของฉัน","My card")}</b><small>${t("แตะดูบทบาทและข้อมูลล่าสุด","Peek at your role and updates")}</small></span>${icon("eye")}</button>`:"";
 const reset=state.admin?`<button id="reset" data-do="reset" class="wide ${over?"gold":"plain"}">${icon("redo")}${over?t("จัดสำรับรอบใหม่","Set up next round"):t("ยกเลิกรอบ","Cancel this round")}</button>`:"";
 const privateMap=state.canMap&&p!=="classic"?`<button class="wide" id="map" data-do="map">${icon("lock")}${t("เปิดผังบทบาทส่วนตัว","Private role map")}</button>`:"";
 if(over)return `<div class="narrow">${hero(title,t("จบรอบ · ผู้เล่น "+state.players+" คน","Round complete · "+state.players+" players"),badge())}${peek}<section class="box"><h3>${t("ไพ่ยังเป็นความลับ","Cards stay private")}</h3><p>${t("แต่ละคนดูไพ่ของตัวเองได้จนกว่าจะเริ่มรอบใหม่","Each player can check their own card until the next round.")}</p>${privateMap}${reset}</section></div>`;
 return `<div class="table">${heading}<div class="board"><div class="play">${peek}${p==="draw"?drawGrid():p==="classic"?classic():autoPlay()}</div><div>${lineup()}${privateMap}${reset}</div></div></div>`;
}
function tick(){
 const clock=$("clock");if(!clock)return;
 const left=Math.max(0,Math.ceil((expiry-performance.now())/1000));
 clock.textContent=String(Math.floor(left/60))+":"+String(left%60).padStart(2,"0");
 clock.parentElement.classList.toggle("urgent",left<=10);
 if($("private-time")){
  $("private-time").textContent=clock.textContent;
  $("private-time").parentElement.classList.toggle("urgent",left<=10);
 }
}
setInterval(tick,500);
function render(){
 if(!state)return;
 document.body.dataset.phase=state.phase;
 const lobbyOpen=state.phase==="lobby";
 // Keep the name field and native keyboard mounted as other players arrive.
 if(lobbyOpen&&!state.admin&&!state.me&&$("main").querySelector("#entry")&&$("main").dataset.mode===state.mode)return;
 $("main").dataset.mode=state.mode;
 $("main").innerHTML=lobbyOpen?(state.admin?lobby():guestLobby()):game();
 tick();
}
function updateDeck(){
 custom=true;$("deck").innerHTML=deckBody();
}
function showMap(rows){
 modal(t("ผังบทบาทส่วนตัว","Private role map"),`<div id="role-map">${roleMap(rows)}</div>`,"secret");
 if(state.phase==="classic")clearTimeout(coverTimer);
}
function receive(next){
 if(next.protocol!==2){
  hide();state=null;rt.disconnect();
  $("main").textContent=t("โปรดอัปเดต HostNow เป็น 0.19.0 ขึ้นไปก่อนเปิดเกมนี้","Update HostNow to 0.19.0 or later before hosting this game.");
  return;
 }
 const changed=state?.turn!==next.turn;
 const justDrew=next.phase==="draw"&&next.me?.card&&!state?.me?.card;
 if(changed||!state?.me&&next.me){hide();window.scrollTo(0,0)}
 if(next.me?.done&&$("choices"))hide();
 if(!state||next.round!==state.round){seconds=next.seconds}
 if(!initialized&&next.admin){initialized=true;fetchDecks()}
 state=next;
 if(state.remaining!=null)expiry=performance.now()+state.remaining;
 if(state.phase==="lobby"&&!custom)recipe=suggested(state.seats.length||6);
 if(state.counts&&state.admin){recipe={...state.counts};custom=true}
 if(changed)drawHeader();
 if(state.canMap&&state.phase==="classic"&&$("role-map"))$("role-map").innerHTML=roleMap();
 render();
 if(justDrew)window.scrollTo(0,0);
}
document.addEventListener("input",e=>{if(e.target.id==="nickname")nickname=e.target.value});
document.addEventListener("change",e=>{if(e.target.id==="seconds")seconds=+e.target.value});
document.addEventListener("submit",e=>{
 if(e.target.id!=="entry")return;
 e.preventDefault();
 if(!nickname.trim()){$("nickname").focus();return}
 send("join",{name:nickname,avatar:avatarID});
});
function perform(op){
 const me=state?.me;
 switch(op){
 case "close":hide();break;
 case "lang":
  hide();english=!english;
  try{localStorage.setItem("moon.lang",english?"en":"th")}catch{}
  drawHeader();$("main").replaceChildren();render();break;
 case "guide":guide();break;
 case "sit":modal(t("ร่วมเป็นผู้เล่น","Join the village"),registration());break;
 case "leave":send("leave");break;
 case "suggest":recipe=suggested(state.seats.length||6);updateDeck();custom=false;break;
 case "save":saveDeck();break;
 case "decks":if(!saving)fetchDecks().then(ok=>{if(ok&&$("deck")&&!saving)listDecks()});break;
 case "deal":if(!deckStatus())send("deal",{mode:state.mode,seconds,deck:recipe});break;
 case "peek":roleCard(me.role,true);break;
 case "act":chooseAction();break;
 case "lock":
  if(send("act",{move:action,target,second}))hide();
  break;
 case "discussed":case "fill":send(op);break;
 case "map":
  if(state.canMap){
   if(state.phase==="classic")showMap(state.seats);
   else send("map");
  }
  break;
 case "finish":
  modal(t("ประกาศผล","Declare a result"),`<p>${t("เลือกผลเพื่อจบเกม ผู้เล่นยังเห็นเฉพาะไพ่ตัวเอง","Choose the result. Each player will still see only their own card.")}</p><div class="result-options">${Object.entries(winners()).filter(([k])=>!["killer","jester"].includes(k)||state.inPlay[k]).map(([k,v])=>`<button data-winner="${k}">${v}</button>`).join("")}</div>`);
  break;
 case "reset":
  if(state.phase==="over")send("reset");
  else ask(t("ยกเลิกรอบนี้หรือไม่","Cancel this round?"),t("ระบบจะเก็บที่นั่งและทิ้งไพ่ทั้งหมดโดยไม่เฉลย","Keep the seats and discard all cards without revealing them."),t("ยกเลิกรอบ","Cancel round"),()=>send("reset"),true);
 }
}
document.addEventListener("click",e=>{
 const btn=e.target.closest("button");if(!btn||btn.disabled)return;
 const d=btn.dataset;
 if(d.do)return perform(d.do);
 if(d.avatar!=null){
  avatarID=+d.avatar;
  document.querySelectorAll("[data-avatar]").forEach(b=>b.setAttribute("aria-pressed",String(b===btn)));
 }
 if(d.mode){
  if(d.mode==="classic"&&state.me)return notify(t("ลุกจากวงก่อนเปลี่ยนเป็น Classic","Leave your seat before switching to Classic"));
  send("mode",{mode:d.mode});
 }
 if(d.kick){
  const id=+d.kick;
  ask(t("นำผู้เล่นออกจากวง","Remove player"),person(id),t("นำออก","Remove"),()=>send("kick",{target:id}),true)
 }
 if(d.step){
  const r=btn.closest("[data-role]").dataset.role;
  recipe[r]=(recipe[r]||0)+Number(d.step);
  if(!recipe[r])delete recipe[r];
  updateDeck();
 }
 if(d.info)roleCard(d.info);
 if(d.recipe!=null){
  const raw=recipes[+d.recipe].data.cards;
  recipe=Object.fromEntries(Object.keys(roles()).filter(k=>raw[k]).map(k=>[k,raw[k]]));
  hide();updateDeck();
 }
 if(d.forget!=null){
  const r=recipes[+d.forget];
  ask(t("ลบสำรับนี้ไหม","Delete this deck?"),esc(r.data.title),t("ลบ","Delete"),async()=>{
   try{await HostNow.store.remove("decks",r.record_id);await fetchDecks();listDecks()}catch{notify(t("ลบไม่สำเร็จ","Delete failed"))}
  },true);
 }
 if(d.pick)send("pick",{target:+d.pick});
 if(d.mark)send("mark",{target:+d.mark});
 if(d.winner)send("finish",{move:d.winner});
 if(d.action){action=d.action;target=second=0;updateChoice()}
 if(d.target){
  const id=+d.target;
  if(["see","link"].includes(action)&&target&&target!==id&&!second)second=id;
  else{target=id;second=0}
  updateChoice();
 }
});
rt.on("moon",receive);
rt.on("moon_map",({turn,seats})=>{
 if(state?.canMap&&state.turn===turn&&!document.hidden)showMap(seats);
});
rt.onError(code=>{
 const errors={
  taken:t("ชื่อนี้มีคนใช้แล้ว","Name already taken"),name:t("ตรวจชื่อผู้เล่นอีกครั้ง","Check your name"),
  card:t("ไพ่ถูกหยิบแล้ว ลองเลือกใบอื่น","That card is taken. Pick another."),
  stale:t("ช่วงเกมเปลี่ยนไปแล้ว","This turn has ended."),mode:t("ตรวจโหมดและเวลาอีกครั้ง","Check the mode and timer"),
  move:t("ตานี้ใช้คำสั่งนี้ไม่ได้","This action is unavailable."),
  balance:t("ตรวจสัดส่วนฝ่ายหมาป่า","Check the pack size"),size:t("ผู้เล่น 4–24 คน ต้องมีไพ่ครบคนและไม่เกิน 48 ใบ","Use 4–24 seats and at least one card each, up to 48"),
  offline:t("มีผู้เล่นออฟไลน์","A player is offline"),full:t("ครบ 24 ที่นั่งแล้ว","All 24 seats are taken"),
  rate_limited:t("พักสักครู่แล้วลองใหม่","Please slow down and retry")
 };
 notify(errors[code]||t("ทำรายการไม่ได้ ลองใหม่อีกครั้ง","Couldn't apply the change. Try again."));
});
rt.onStatus(({state:status})=>{
 connected=status==="connected";
 $("net").hidden=connected;
 if(connected){rt.emit("moon",{op:"sync"});return}
 cover();
 $("net").textContent=status==="closed"?t("การเชื่อมต่อสิ้นสุดแล้ว เปิดลิงก์ล่าสุดเพื่อเข้าร่วมใหม่","Session ended. Open the latest link to rejoin."):t("กำลังเชื่อมต่อกับโฮสต์…","Connecting to the host…");
});
drawHeader();rt.connect();
