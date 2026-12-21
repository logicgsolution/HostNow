"use strict";
let records=[],publication=null,selected="",draft=null,editing=0,dirty=false,busy=false,mode="edit",drawer=false;
const activeKey=()=>publication?.data.open?publication.data.key:"";
const active=()=>!!selected&&activeKey()===selected;
const publicationData=(form,key)=>({open:true,key,form,schema:responseSchema(form)});
function changed(){
 dirty=true;
 const status=$("save-state");if(status)status.textContent=t("ยังไม่บันทึก","Unsaved");
}
function modal(title,body,wide=false){
 const el=$("dialog");
 if($("toast"))document.body.append($("toast"));
 el.className=wide?"wide":"";
 el.innerHTML=`<div class="dialog-head"><h2 id="dialog-title">${title}</h2><button class="icon-btn" type="button" id="close-dialog" aria-label="${t("ปิด","Close")}">${icon("close")}</button></div>${body}`;
 if(!el.open)el.showModal();
 $("close-dialog").onclick=()=>el.close();
 el.onclose=()=>{if(el.open)return;if($("toast"))document.body.append($("toast"));el.replaceChildren()};
 el.scrollTop=0;
}
function confirmBox(title,message,yes,action,destructive=false){
 modal(title,`<div class="confirm"><p>${esc(message)}</p><div class="controls"><button class="outline" id="cancel">${t("ยกเลิก","Cancel")}</button><button id="confirm" class="${destructive?"danger":"primary"}">${yes}</button></div></div>`);
 $("cancel").onclick=()=>$("dialog").close();$("cancel").focus();
 $("confirm").onclick=()=>{$("dialog").close();action()};
}
function leave(action){
 if(busy)return;
 if(!dirty)return action();
 confirmBox(t("มีการแก้ไขที่ยังไม่บันทึก","Unsaved changes"),t("หากออกตอนนี้ การเปลี่ยนแปลงล่าสุดจะหายไป","Leaving now discards your latest changes."),t("ออกโดยไม่บันทึก","Discard changes"),action,true);
}
function choose(row){
 selected=row?.record_id||"";
 draft=row?JSON.parse(JSON.stringify(row.data)):null;
 if(draft)draft.items=draft.items.map(q=>({...question(q.type),...q}));
 editing=0;dirty=false;drawer=false;mode=draft?.locked?"report":"edit";rowIndex=0;reportView="summary";
 draw();window.scrollTo(0,0);
}
function startDraft(f){
 selected="";draft=f;editing=0;dirty=true;drawer=false;mode="edit";draw();window.scrollTo(0,0);
 $("title")?.focus({preventScroll:true});
}
function templateGrid(){
 return `<div class="templates">${templates().map(([mark,title,theme,,items],i)=>`<button data-template="${i}" data-theme="${theme}">
 <span class="tile">${icon(mark,24)}</span><span>${esc(title)}<small>${i?items.length+t(" ข้อ · แก้ไขได้"," editable questions"):t("กำหนดคำถามเอง","Write your own questions")}</small></span>${icon("arrow",16)}</button>`).join("")}</div>`;
}
function bindTemplates(root){
 root.querySelectorAll("[data-template]").forEach(btn=>btn.onclick=()=>{
   $("dialog").close();startDraft(newSurvey(+btn.dataset.template));
 });
}
function newDialog(){
 modal(t("สร้างแบบสอบถาม","Create a survey"),templateGrid());bindTemplates($("dialog"));
}
function statusLabel(isOpen,locked){
 return `<span class="state ${isOpen?"open":locked?"closed":"draft"}">${isOpen?t("เปิดรับอยู่","Open"):locked?t("ปิดรับแล้ว","Closed"):t("ฉบับร่าง","Draft")}</span>`;
}
function drawLibrary(){
 const counts=new Map();
 for(const r of savedRows.concat(tail))counts.set(r.data.key,(counts.get(r.data.key)||0)+1);
 const list=[...records].sort((a,b)=>Number(b.record_id===activeKey())-Number(a.record_id===activeKey())||b.updated_at.localeCompare(a.updated_at));
 $("library").innerHTML=`<div class="side-title"><h2>${t("แบบสอบถามของฉัน","My surveys")}</h2><button id="hide-list" class="icon-btn" aria-label="${t("ปิด","Close")}">${icon("close")}</button></div>
 <button id="new" class="primary">${icon("plus",18)}${t("สร้างแบบสอบถาม","New survey")}</button>
 <div class="library-list">${list.map(row=>`<button data-record="${esc(row.record_id)}" aria-current="${row.record_id===selected}">
 <span>${esc(row.data.title||t("ยังไม่มีชื่อ","Untitled"))}</span><small>${statusLabel(row.record_id===activeKey(),row.data.locked)} ${row.data.locked?(counts.get(row.record_id)||0)+t(" คำตอบ"," responses"):row.data.items.length+t(" ข้อ"," questions")}</small></button>`).join("")||`<p class="placeholder">${t("แบบสอบถามที่บันทึกจะแสดงที่นี่","Your saved surveys will appear here.")}</p>`}</div>
 <div class="side-note">${icon("lock",17)} <span>${t("ร่างและคำตอบอยู่ในเครื่องโฮสต์ ผู้เข้าร่วมเห็นเฉพาะแบบที่เปิดรับ","Drafts and responses stay on the host. Guests see only the open survey.")}</span></div>`;
 $("new").onclick=()=>leave(newDialog);
 $("hide-list").onclick=()=>toggleList(false);
 $("library").querySelectorAll("[data-record]").forEach(b=>b.onclick=()=>{
  if(b.dataset.record===selected){toggleList(false);return}
  leave(()=>choose(records.find(r=>r.record_id===b.dataset.record)));
 });
}
function toggleList(value){
 drawer=value;$("main").classList.toggle("expanded",value);
 $("show-list").setAttribute("aria-expanded",String(value));
 if(value)$("hide-list").focus();else $("show-list").focus({preventScroll:true});
}
function draw(){
 $("main").removeAttribute("aria-busy");
 $("main").className=drawer?"expanded":"";
 $("main").innerHTML=`<button id="show-list" aria-expanded="${drawer}">${icon("folder")}${t("แบบสอบถามของฉัน","My surveys")} ${icon("down",15)}</button>
 <div class="workspace"><div id="shade"></div><aside id="library"></aside><article id="work"></article></div>`;
 $("show-list").onclick=()=>toggleList(true);
 $("shade").onclick=()=>toggleList(false);
 drawLibrary();
 if(!draft){
   $("work").innerHTML=`<section class="welcome"><div class="hero"><div><h1>${t("อยากถามอะไร<br>ผู้เข้าร่วมบ้าง","What would you<br>like to ask?")}</h1><p>${t("เริ่มจากตัวอย่างหรือเขียนคำถามเอง แล้วแชร์ QR เมื่อพร้อมรับคำตอบ","Start with a template or write your own questions. Share the QR when ready.")}</p></div>${artwork()}</div>
   <h2>${t("เลือกจุดเริ่มต้น","Choose a starting point")}</h2>${templateGrid()}</section>`;
   bindTemplates($("work"));return;
 }
 const locked=draft.locked;
 $("work").innerHTML=`<div class="toolbar"><div class="toolbar-label">${statusLabel(active(),locked)}
 ${locked?"":`<small id="save-state">${dirty?t("ยังไม่บันทึก","Unsaved"):t("บันทึกแล้ว","Saved")}</small>`}</div>
 <div class="controls">
 <button id="preview" class="outline">${icon("eye",17)} ${t("ตัวอย่าง","Preview")}</button>
 ${locked?`<button id="duplicate" class="outline">${icon("copy",17)} ${t("ทำสำเนา","Duplicate")}</button>`:`<button id="save" class="outline">${t("บันทึกร่าง","Save draft")}</button>`}
 <button id="publish" class="${active()?"danger":"primary"}">${active()?t("ปิดรับคำตอบ","Close survey"):t("เปิดรับคำตอบ","Open survey")}</button>
 </div></div>
 ${locked?`<section class="report-title"><h1>${esc(draft.title)}</h1>
 <p>${active()?t("แชร์ QR จากแดชบอร์ด HostNow ได้เลย ปิดหน้าแอดมินได้ระหว่างรับคำตอบ","Share the HostNow dashboard QR. You can leave App Admin while collecting responses."):t("ทำสำเนาเพื่อแก้ไขคำถามโดยเก็บผลชุดเดิมไว้","Duplicate to edit questions and preserve these results.")}</p>
 <div class="tabs"><button id="results-tab" aria-pressed="${mode==="report"}">${icon("chart")}${t("ผลตอบกลับ","Results")}</button>
 <button id="questions-tab" aria-pressed="${mode==="form"}">${icon("form")}${t("คำถาม","Questions")}</button></div></section>
 ${mode==="report"?'<div id="report"></div>':`<div id="readonly" inert>${surveyHTML(draft,{},true)}</div>`}`:
 `${settings()}${selected?`<button id="discard" class="text">${icon("bin",16)}${t("ลบฉบับร่าง","Delete draft")}</button>`:""}`}`;
 $("preview").onclick=preview;
 $("publish").onclick=togglePublication;
 if(locked){
  // The interactive preview in the dialog owns the form IDs.
  $("readonly")?.querySelectorAll("[id]").forEach(node=>node.removeAttribute("id"));
  $("duplicate").onclick=()=>startDraft({...JSON.parse(JSON.stringify(draft)),title:(t("สำเนา ","Copy of ")+draft.title).slice(0,100),locked:false});
  $("results-tab").onclick=()=>{mode="report";draw();refreshResults(false)};
  $("questions-tab").onclick=()=>{mode="form";draw()};
  if(mode==="report")drawReport();
 }else{
  wireSettings();
  $("save").onclick=()=>busyTask(()=>saveDraft(false));
  if($("discard"))$("discard").onclick=()=>confirmBox(t("ลบฉบับร่างนี้ไหม","Delete this draft?"),draft.title,t("ลบฉบับร่าง","Delete draft"),()=>busyTask(async()=>{
   await HostNow.store.remove("forms",selected);records=records.filter(r=>r.record_id!==selected);
   choose(records.find(r=>r.record_id===activeKey())||records[0]);
  }),true);
 }
}
function preview(){
 if(!draft.locked&&!validateForm())return;
 const f=normalized(draft);
 modal(t("ตัวอย่างหน้าผู้ตอบ","Respondent preview"),surveyHTML(f,{},true),true);
 wireForm(f,{},()=>{
   modal(t("ตัวอย่างหน้าขอบคุณ","Confirmation preview"),`<div class="message">${artwork(true)}<h2>${t("ส่งคำตอบแล้ว","Response saved")}</h2><p>${esc(f.thanks||t("ขอบคุณที่แบ่งปันความคิดเห็น","Thank you for your feedback."))}</p>
   <button id="back-preview" class="outline">${t("กลับไปดูตัวอย่าง","Back to preview")}</button></div>`);
   $("back-preview").onclick=preview;
 });
}
async function busyTask(task){
 if(busy)return;
 busy=true;$("main").inert=true;$("lang").disabled=true;
 try{await task()}catch(e){notify(errorText(e))}
 finally{busy=false;$("main").inert=false;$("lang").disabled=false}
}
async function saveDraft(lock){
 const body=normalized(draft);
 if(!body.title)body.title=t("แบบสอบถามไม่มีชื่อ","Untitled survey");
 if(size(body)>63000){notify(t("เนื้อหายาวเกินไป กรุณาแบ่งชุด","Please split this long survey."));return false}
 body.locked=lock;
 const result=await HostNow.store.set("forms",body,{recordId:selected||undefined});
 const row={record_id:result.record_id,data:body,updated_at:new Date().toISOString()};
 records=[row,...records.filter(r=>r.record_id!==row.record_id)];
 selected=row.record_id;draft.title=body.title;draft.locked=lock;dirty=false;
 if(!lock){draw();notify(t("บันทึกฉบับร่างแล้ว","Draft saved"))}
 return true;
}
function togglePublication(){
 const closing=active();
 if(!closing&&!draft.locked&&!validateForm())return;
 if(!closing&&activeKey()){
   notify(t("ปิดแบบที่เปิดรับอยู่ก่อน แล้วจึงเปิดแบบนี้","Close the current survey before opening this one."));return;
 }
 confirmBox(closing?t("ปิดรับคำตอบไหม","Close this survey?"):t("เปิดรับคำตอบไหม","Open this survey?"),
   closing?t("ผู้เข้าร่วมจะส่งคำตอบเพิ่มไม่ได้ คุณเปิดรับต่อได้ภายหลัง ผลที่บันทึกแล้วยังอยู่","New submissions will stop. Existing results stay saved. You can reopen later."):
   t("ผู้เข้าร่วมที่มีลิงก์ห้องจะเห็นคำถามทันที หลังเปิดรับแล้วให้ทำสำเนาหากต้องการแก้ไขคำถาม","Guests with the room link will see these questions. After opening, duplicate the survey to edit questions."),
   closing?t("ปิดรับคำตอบ","Close survey"):t("เปิดรับคำตอบ","Open survey"),()=>busyTask(async()=>{
    const latest=(await HostNow.store.all("publication"))[0];
    if((latest?.data.open?latest.data.key:"")!==activeKey()){
     publication=latest;draw();notify(t("สถานะเปลี่ยนแล้ว โปรดตรวจอีกครั้ง","Status changed. Please review."));return;
    }
    if(!closing&&!draft.locked&&!(await saveDraft(true)))return;
    const data=closing?{open:false,key:selected}:publicationData(normalized(draft),selected);
    try{
      const result=await HostNow.store.set("publication",data,{recordId:latest?.record_id});
      publication={record_id:result.record_id,data};
      HostNow.rt.emit("survey_update",{});
      notify(closing?t("ปิดรับคำตอบแล้ว","Survey closed"):t("เปิดรับแล้ว แชร์ QR จากหน้าโฮสต์ได้เลย","Open. Share the QR from HostNow."));
    }finally{mode="report";reportView="summary";draw()}
    await refreshResults(false);
   }),closing);
}
async function init(){
 try{
  const s=await HostNow.session();
  if(s.role!=="GM")throw {status:403};
  const [forms,pub]=await Promise.all([HostNow.store.all("forms"),HostNow.store.all("publication"),readResponses()]);
  records=forms.filter(r=>Array.isArray(r.data?.items)&&r.data.items.length);
  publication=pub[0];choose(records.find(r=>r.record_id===activeKey())||records.at(-1));
  HostNow.rt.on("response_saved",scheduleResults);
  HostNow.rt.onStatus(({state})=>{if(state==="connected")scheduleResults()});
  HostNow.rt.connect();
  document.addEventListener("visibilitychange",()=>{if(!document.hidden)scheduleResults()});
  document.addEventListener("keydown",e=>{if(drawer&&e.key==="Escape"&&!$("dialog").open)toggleList(false)});
 }catch(e){
   $("main").innerHTML=`<div class="message"><p>${errorText(e)}</p><button id="retry" class="outline">${t("ลองอีกครั้ง","Try again")}</button></div>`;
   $("retry").onclick=init;
 }
}
header(true,draw);init();
