"use strict";
// Only the isolated App Admin origin serves this script.
const Control=(()=>{
  let sets=[],bank=[],loading=true,failed=false,request=0,busy=false;
  const samples=()=>[
    {question:t("สัตว์ชนิดใดนอนหลับโดยยืนได้","Which animal can sleep standing up?"),choices:[t("ม้า","Horse"),t("แมว","Cat"),t("กระต่าย","Rabbit"),t("โลมา","Dolphin")],correct:0,seconds:20},
    {question:t("พักเบรกนี้อยากกินอะไร","What should we have at break time?"),choices:[t("ไอศกรีม","Ice cream"),t("ผลไม้","Fruit"),t("ขนมปัง","Bread")],correct:-1,seconds:30}
  ];
  function render(){
    if(!$("library"))return;
    $("library").innerHTML=`<div class="panelhead"><h2>${icon("bolt")}${t("คลังคำถาม","Question bank")}</h2></div>
      <button id="new-question" class="primary">${icon("plus")} ${t("สร้างคำถามหรือโหวต","New quiz or poll")}</button>
      <button id="new-set" class="secondary">${icon("trophy",17)} ${t("สร้างชุดเกม","New game set")}</button>
      <div class="scroll-bank"><div id="sets-list"></div><div id="bank"></div>
      <label class="theme-label">${t("ธีมห้อง","Theme")}<select id="theme">${[["paper",t("คาเฟ่","Café")],["school",t("ห้องเรียน","Classroom")],["stage",t("ปาร์ตี้","Party")]].map(([v,w])=>`<option value="${v}" ${match.theme===v?"selected":""}>${w}</option>`).join("")}</select></label></div>`;
    $("new-set").onclick=()=>builder();
    $("theme").onchange=()=>cmd("theme",{theme:$("theme").value});
    $("new-question").onclick=()=>editor();
    refresh();
  }
  function refresh(){
    if(!$("bank"))return;
    setsPanel();
    const playing=match.id||round&&!round.closed;
    const deck=[...bank,...samples().map(data=>({sample:true,data}))];
    $("bank").innerHTML=(failed?`<button class="link" id="reload-bank">${t("อ่านคลังไม่ได้ กดเพื่อลองใหม่","Couldn’t load. Retry")}</button>`:loading?`<p class="hint">${t("กำลังอ่านคลัง…","Loading…")}</p>`:"")+
      deck.map(({data:q,sample},i)=>`${i===bank.length?`<h4>${t("ตัวอย่างพร้อมเล่น","Try a sample")}</h4>`:""}
        <div class="question-row">
        <div class="eyebrow"><span>${icon(q.correct<0?"vote":"bolt",15)}${q.correct<0?t("โหวต","Poll"):t("คำถาม","Quiz")}</span> · ${q.seconds} ${t("วิ","sec")}</div>
        <h3>${esc(q.question)}</h3>
        <div class="row-actions"><button class="secondary launch" data-launch="${i}" ${playing||waiting||!ready?"disabled":""}>${t("ส่งเข้าห้อง","Launch")} ${icon("arrow",16)}</button>
        <button class="link edit" data-edit="${i}">${sample?t("ใช้เป็นต้นแบบ","Copy"):t("แก้ไข","Edit")}</button></div></div>`).join("");
    if($("reload-bank"))$("reload-bank").onclick=load;
    $("bank").onclick=e=>{
      const launch=e.target.closest("[data-launch]"),edit=e.target.closest("[data-edit]");
      if(edit)return editor(deck[Number(edit.dataset.edit)]);
      if(!launch||waiting||!ready)return;
      const d=deck[Number(launch.dataset.launch)].data;
      if(send("ask",{question:d.question,choices:d.choices,seconds:d.seconds,correct:d.correct},true))refresh();
    };
  }
  async function load(){
    const current=++request;
    try {
      const [rows,games]=await Promise.all([HostNow.store.all("question_bank"),HostNow.store.all("game_sets")]);
      if(current!==request||stopped)return;
      sets=games.filter(x=>Array.isArray(x.data.deck)&&x.data.deck.every(q=>q&&typeof q.question==="string")).reverse();
      bank=rows.filter(({data:d})=>typeof d.question==="string"&&Array.isArray(d.choices)&&
        d.choices.every(v=>typeof v==="string")&&Number.isInteger(d.correct)&&Number.isInteger(d.seconds)).reverse();
      failed=false;
    }catch{failed=true}
    finally{loading=false;if(current===request)refresh()}
  }
  function modal(title,body){
    const el=$("modal");
    if($("toast"))document.body.append($("toast"));
    el.innerHTML=`<div class="panelhead"><h2>${title}</h2><button type="button" id="close" aria-label="${t("ปิด","Close")}">${icon("close")}</button></div>${body}`;
    if(!el.open)el.showModal();
    $("close").onclick=()=>{if(!busy)el.close()};
    el.oncancel=e=>{if(busy)e.preventDefault()};
    el.onclose=()=>{
      if($("toast"))document.body.append($("toast"));
      el.replaceChildren();
    };
  }
  function editor(item={}){
    const d=item.data||{question:"",choices:[],correct:0,seconds:20};
    let poll=d.correct<0,right=poll?0:d.correct;
    modal(item.record_id?t("แก้ไขคำถาม","Edit question"):t("เตรียมคำถาม","Prepare a question"),`
      <form id="editor" autocomplete="off">
        <div class="toggle"><button type="button" id="quiz">${icon("bolt",17)} ${t("แข่งตอบ","Quiz")}</button>
        <button type="button" id="poll">${icon("vote",17)} ${t("โหวต","Poll")}</button></div>
        <button type="button" id="binary" class="link">${t("ใช้ตัวเลือก ถูก / ผิด","Use True / False")}</button>
        <label for="prompt">${t("คำถาม","Question")}</label>
        <textarea id="prompt" required rows="2" maxlength="220" placeholder="${t("อยากถามอะไรในห้องนี้","Ask your room something")}">${esc(d.question)}</textarea>
        <div class="caption" id="explain"></div>
        ${[0,1,2,3].map(i=>`<div class="option">
          <button type="button" data-right="${i}" aria-label="${t("เฉลย","Correct")} ${"ABCD"[i]}">${"ABCD"[i]}</button>
          <input id="o${i}" value="${esc(d.choices[i])}" maxlength="80" ${i<2?"required":""} aria-label="${t("ตัวเลือก","Choice")} ${"ABCD"[i]}" placeholder="${t("ตัวเลือก","Choice")} ${"ABCD"[i]}${i>=2?t(" (เว้นได้)"," (optional)"):""}">
        </div>`).join("")}
        <label class="time-label" for="duration">${icon("clock",17)}${t("เวลาตอบ","Time limit")}
          <select id="duration">${[5,10,15,20,30,45,60,90,120].map(n=>`<option value="${n}" ${n===d.seconds?"selected":""}>${n} ${t("วินาที","seconds")}</option>`).join("")}</select>
        </label>
        <p class="formerror" id="formerror" role="alert"></p>
        <div class="row-actions">${item.record_id?`<button type="button" id="delete" class="link danger">${t("ลบ","Delete")}</button>`:""}
          <button class="primary" id="save-question">${t("บันทึกในคลัง","Save to bank")}</button></div>
      </form>`);
    function mark(){
      $("quiz").setAttribute("aria-pressed",String(!poll));$("poll").setAttribute("aria-pressed",String(poll));
      $("explain").textContent=poll?t("ใส่ 2–4 ตัวเลือก โหวตไม่มีคะแนน","Add 2–4 options. Polls award no points."):t("แตะ A–D เพื่อเลือกเฉลย · ตอนนี้ตอบ ","Tap A–D to mark the correct answer · ")+"ABCD"[right];
      document.querySelectorAll("[data-right]").forEach((b,i)=>{
        b.disabled=poll;b.setAttribute("aria-pressed",String(!poll&&i===right));
        b.innerHTML="ABCD"[i]+(!poll&&i===right?icon("check",13):"");
      });
    }
    $("binary").onclick=()=>{poll=false;right=0;$("o0").value=t("ถูก","True");$("o1").value=t("ผิด","False");$("o2").value="";$("o3").value="";mark()};
    $("quiz").onclick=()=>{poll=false;mark()};
    $("poll").onclick=()=>{poll=true;mark()};
    document.querySelectorAll("[data-right]").forEach((b,i)=>b.onclick=()=>{right=i;mark()});
    mark();
    async function commit(remove,data){
      if(busy)return;
      busy=true;
      $("save-question").disabled=true;
      try{
        if(remove)await HostNow.store.remove("question_bank",item.record_id);
        else await HostNow.store.set("question_bank",data,{recordId:item.record_id});
        if(stopped)return;
        $("modal").close();
        toast(remove?t("ลบคำถามแล้ว","Question deleted"):t("บันทึกแล้ว เลือกส่งเข้าห้องเมื่อพร้อม","Saved. Launch it when ready."));
        await load();
      }catch{
        if($("formerror"))$("formerror").textContent=t("บันทึกไม่ได้ ตรวจสถานะโฮสต์และลองใหม่","Check the host status and retry.");
      }finally{busy=false;if($("save-question"))$("save-question").disabled=false}
    }
    if($("delete"))$("delete").onclick=()=>{
      $("delete").textContent=t("ยืนยันลบข้อนี้","Confirm delete");
      $("delete").onclick=()=>commit(true);
    };
    $("editor").onsubmit=e=>{
      e.preventDefault();
      const question=$("prompt").value.trim().replace(/\s+/g," ");
      const options=[0,1,2,3].map(i=>$("o"+i).value.trim());
      const choices=options.filter(Boolean);
      if(!question||choices.length<2||new Set(choices.map(v=>v.toLowerCase())).size!==choices.length||choices.some((v,i)=>v!==options[i])){
        $("formerror").textContent=t("ใส่คำถามและตัวเลือกที่ไม่ซ้ำกัน 2–4 ข้อ เรียงจาก A","Enter a question and 2–4 distinct choices, starting at A.");return;
      }
      if(!poll&&!choices[right]){$("formerror").textContent=t("เลือกเฉลยที่มีข้อความ","Select a non-empty correct answer.");return}
      commit(false,{question,choices,correct:poll?-1:right,seconds:Number($("duration").value)});
    };
  }
  function setsPanel(){
    const host=$("sets-list");if(!host)return;
    const locked=!!(match.id&&match.phase!=="final"||round&&!round.closed||waiting||!ready);
    host.innerHTML=sets.map(({data:d},i)=>`<div class="saved-set"><b>${esc(d.title)}</b><small>${esc(modes()[d.mode])} · ${d.deck.length} ${t("ข้อ",d.deck.length===1?"item":"items")}</small>
      <div class="row-actions"><button class="secondary" data-setup="${i}" ${locked?"disabled":""}>${t("เปิดห้องรอ","Open lobby")}</button>
      <button class="link" data-change="${i}">${t("แก้ไข","Edit")}</button></div></div>`).join("");
    host.onclick=e=>{
      const a=e.target.closest("[data-setup]"),b=e.target.closest("[data-change]");
      if(a)cmd("setup",{set_id:sets[+a.dataset.setup].record_id});
      if(b)builder(sets[+b.dataset.change]);
    };
  }
  function builder(row={}){
    const d=row.data||{},items=[...bank.map(x=>x.data),...samples()];
    const deck=(d.deck||[]).map(x=>({...x}));
    modal(t("เตรียมชุดเกม","Game set"),`<form id="set-form">
      <label>${t("ชื่อเกม","Game title")}<input id="set-title" maxlength="56" required value="${esc(d.title)}" placeholder="${t("เช่น ทายใจเพื่อนรอบเย็น","Friday challenge")}"></label>
      <label>${t("กติกา","Mode")}<select id="set-mode">${Object.entries(modes()).map(([id,name])=>`<option value="${id}" ${id===d.mode?"selected":""}>${name}</option>`).join("")}</select></label>
      <small id="rule-hint"></small>
      <div class="rules">${[["auto",t("เล่นต่ออัตโนมัติหลังเฉลย 5 วินาที","Advance 5 seconds after reveal")],["streak",t("โบนัสตอบถูกติดกัน สูงสุด 25 แต้ม","Correct streak bonus up to 25")],["no_speed",t("ไม่คิดโบนัสความเร็ว","Disable speed bonus")]].map(([id,name])=>`<label><input id="${id}" type="checkbox" ${d[id]?"checked":""}>${name}</label>`).join("")}</div>
      <h3>${t("ลำดับการเล่น","Play order")}</h3>
      <div id="order"></div><label>${t("เพิ่มข้อจากคลัง","Add from bank")}<select id="source">${items.map((x,i)=>`<option value="${i}">${esc(x.question)}</option>`).join("")}</select></label>
      <button type="button" class="secondary" id="add-item">${icon("plus",16)} ${t("เพิ่มในชุด","Add to set")}</button>
      <p id="set-error" role="alert" class="formerror"></p>
      <div class="row-actions">${row.record_id?`<button type="button" id="delete-set" class="link danger">${t("ลบชุด","Delete set")}</button>`:""}<button class="primary" id="save-set">${t("บันทึกชุดเกม","Save set")}</button></div>
    </form>`);
    function showOrder(){
      $("order").innerHTML=deck.map((it,i)=>`<div class="set-item"><span>${i+1}. ${esc(it.question)}</span>
        <button type="button" aria-label="${t("เลื่อนขึ้น","Move up")}" data-up="${i}" ${i?"":"disabled"}>↑</button><button type="button" aria-label="${t("นำออก","Remove")}" data-cut="${i}">×</button>
        ${it.correct>=0?`<label><input type="checkbox" data-double="${i}" ${it.double?"checked":""}>${t("ข้อลับ ×2","Mystery ×2")}</label>`:""}</div>`).join("")||`<small>${t("เลือก 1–30 ข้อ ระบบคัดลอกคำถามไว้ในชุดนี้","Choose 1–30 items. Each set keeps its own copy.")}</small>`;
    }
    const hint=()=>$("rule-hint").textContent=({
      classic:t("ใช้เวลาที่กำหนดในแต่ละข้อ","Uses each question’s time limit."),
      speed:t("มีเวลาตอบเพียง 5 วินาทีต่อข้อ","Five seconds per question."),
      survival:t("ตอบผิดแล้วเชียร์ต่อได้จนเริ่มเกมใหม่","An incorrect answer makes you a spectator."),
      team:t("แบ่งสองทีมสลับตามลำดับเข้าห้อง รวมแต้มสมาชิก","Two teams alternate by room join order. Player scores add up.")
    })[$("set-mode").value];
    $("set-mode").onchange=hint;hint();showOrder();
    $("add-item").onclick=()=>{if(deck.length>=30)return;deck.push({...items[+$("source").value]});showOrder()};
    $("order").onclick=e=>{
      const {up,cut,double}=e.target.dataset;
      if(double!==undefined){deck[+double].double=e.target.checked;return}
      if(up!==undefined&&+up>0){const i=+up;[deck[i-1],deck[i]]=[deck[i],deck[i-1]]}
      else if(cut!==undefined)deck.splice(+cut,1);else return;
      showOrder();
    };
    async function save(remove){
      if(busy)return;
      const data={title:$("set-title").value.trim(),deck,mode:$("set-mode").value,auto:$("auto").checked,streak:$("streak").checked,no_speed:$("no_speed").checked};
      if(!remove&&(!deck.length||!data.title||new TextEncoder().encode(JSON.stringify(data)).length>54000)){
        $("set-error").textContent=t("ใส่ชื่อและเลือก 1–30 ข้อ หากข้อความยาวให้แบ่งชุดย่อย","Name this set and add 1–30 items. Split large sets.");return;
      }
      busy=true;$("save-set").disabled=true;
      try{
        if(remove)await HostNow.store.remove("game_sets",row.record_id);
        else await HostNow.store.set("game_sets",data,{recordId:row.record_id});
        if(!stopped){$("modal").close();await load()}
      }catch{if($("set-error"))$("set-error").textContent=t("บันทึกไม่ได้ ตรวจพื้นที่จัดเก็บ","Could not save. Check storage.")}
      finally{busy=false;if($("save-set"))$("save-set").disabled=false}
    }
    $("set-form").onsubmit=e=>{e.preventDefault();save(false)};
    if($("delete-set"))$("delete-set").onclick=()=>{$("delete-set").textContent=t("ยืนยันลบชุดนี้","Confirm delete");$("delete-set").onclick=()=>save(true)};
  }
  function confirmAction(action){
    const prompts={
      clear_chat:[t("ลบแชททั้งหมด","Clear chat"),t("ทุกข้อความรวมถึงแชทย้อนหลังจะหายจากห้องทันที เกมและคะแนนยังอยู่","All messages, including earlier pages, will be removed from this room. Games and scores stay.")],
      end_room:[t("ยุติห้อง","End room"),t("จบเกมและลบแชททั้งหมด ผู้เล่นจะเข้าห้องได้อีกครั้งเมื่อคุณเปิดห้องใหม่ คะแนนสะสม รหัสผู้เล่น และคลังคำถามยังอยู่","This ends play, clears chat and closes the room until you reopen it. Scores, player codes and the question bank stay.")],
      clear_scores:[t("ลบคะแนนทั้งหมด","Delete all scores"),t("ลบคะแนนสะสมและประวัติทุกเกมของผู้เล่นทุกคน รวมถึงคะแนนจากรุ่นก่อน ทุกคนจะเริ่มที่ศูนย์ แชทและคลังคำถามยังอยู่","This permanently clears every player’s points and all game history on this host, including earlier versions. Chat and the question bank stay.")]
    };
    const [title,body]=prompts[action];
    const current={match:match.id||"",round:round?.id||""};
    modal(title,`<div id="manage-room" class="confirm-action"><p>${body}</p>
      <p>${t("ย้อนกลับไม่ได้ ไฟล์สำรองเดิมอาจยังมีข้อมูลนี้","This cannot be undone. Earlier backups may still contain this data.")}</p>
      <div class="row-actions"><button id="cancel-action" class="secondary">${t("ยกเลิก","Cancel")}</button><button id="confirm-action" class="primary">${title}</button></div></div>`);
    $("cancel-action").onclick=()=>$("modal").close();
    $("cancel-action").focus();
    $("confirm-action").onclick=()=>{if(send(action,current))$("modal").close()};
  }
  function manage(){
    const active=!!(round&&!round.closed||match.id&&match.phase!=="final");
    modal(t("จัดการห้อง","Manage room"),`<div id="manage-room">
      <div class="keep-note">${icon("clock",20)}<span>${t("พักไว้แล้วกลับมาเล่นต่อได้โดยกด หยุดโฮสต์ บนแดชบอร์ด แชทและคะแนนจะยังอยู่","Use Stop on the dashboard for a break. The host keeps chat and points for next time.")}</span></div>
      <h3>${t("ผู้เล่นที่ถูกพักแชท","Muted players")}</h3>
      ${blocked.length?blocked.map((u,i)=>`<button class="secondary" data-unmute="${i}">${esc(u.name)} · ${t("เปิดแชท","Unmute")}</button>`).join(""):`<p>${t("ยังไม่มีผู้เล่นที่ถูกพักแชท","No muted players")}</p>`}
      <div class="room-actions">
        <button id="clear-chat" ${!lines.length&&!older?"disabled":""}>${icon("chat")}<span>${t("ลบแชททั้งหมด","Clear chat")}<small>${t("ลบเฉพาะข้อความ เกมยังเล่นต่อได้","Remove messages and keep playing")}</small></span>${icon("arrow",16)}</button>
        <button id="clear-scores" ${active?"disabled":""}>${icon("trophy")}<span>${t("ลบคะแนนทั้งหมด","Delete all scores")}<small>${active?t("จบเกมหรือปิดรับคำตอบก่อน","Finish the game or close answers first"):t("ลบคะแนนสะสมและประวัติทุกเกม","Clear all points and game history")}</small></span>${icon("arrow",16)}</button>
        <button id="end-room">${icon("close")}<span>${t("ยุติห้อง","End room")}<small>${t("จบเกม ลบแชท และปิดรับผู้เล่น เก็บคะแนนไว้","End play, clear chat and close the room. Keep scores.")}</small></span>${icon("arrow",16)}</button>
      </div></div>`);
    for(const op of ["clear-chat","clear-scores","end-room"])$(op).onclick=()=>confirmAction(op.replace("-","_"));
    document.querySelectorAll("[data-unmute]").forEach(el=>{
      const target=blocked[Number(el.dataset.unmute)].id;
      el.onclick=()=>{send("mute",{target,flag:false});$("modal").close()};
    });
  }
  async function history(){
    modal(t("คะแนนที่บันทึก","Saved scores"),`<div id="records"><p class="hint">${t("กำลังอ่าน…","Loading…")}</p></div>`);
    const target=$("records");
    try{
      const rows=await HostNow.store.all("scores");
      const runs=new Map();
      for(const row of rows){
        if(!Number.isInteger(row.data.points)||!Number.isInteger(row.data.correct)||!Number.isInteger(row.data.attempts)||typeof row.data.name!=="string")continue;
        const key=(row.data.persistent?"ongoing":row.run_id)+"/"+(row.data.game_id||"free");
        if(!runs.has(key))runs.set(key,{id:row.run_id,ongoing:!!row.data.persistent,title:row.data.game_title,when:row.updated_at||row.created_at,items:[]});
        const group=runs.get(key);
        if(row.updated_at>group.when)group.when=row.updated_at;
        group.items.push(row.data);
      }
      target.innerHTML=[...runs].sort((a,b)=>b[1].when.localeCompare(a[1].when)).map(([id,group],idx)=>`<details ${idx===0?"open":""}><summary>${group.title?esc(group.title)+" · ":""}${group.ongoing?(group.title?t("ชุดเกม","Game set"):t("คำถามเดี่ยว","Single quizzes")):t("รุ่นก่อน","Earlier version")} · ${esc(new Date(group.when).toLocaleString(english?"en-GB":"th-TH"))}</summary>${rankRows(group.items)}</details>`).join("")||`<p class="hint">${t("ยังไม่มีคะแนนที่บันทึกไว้","No scores saved yet.")}</p>`;
      if(runs.size){
        const active=!!(round&&!round.closed||match.id&&match.phase!=="final");
        target.insertAdjacentHTML("beforeend",`<button id="erase-history" class="link danger" ${active?"disabled":""}>${active?t("จบเกมก่อนลบคะแนนได้","Finish play before deleting scores"):t("ลบคะแนนทั้งหมด","Delete all scores")}</button>`);
        target.querySelector("#erase-history").onclick=()=>confirmAction("clear_scores");
      }
    }catch{target.textContent=t("อ่านคะแนนไม่ได้ ลองใหม่อีกครั้ง","Could not load scores. Please retry.")}
  }
  return {render,refresh,load,history,manage};
})();
