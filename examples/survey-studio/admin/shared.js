"use strict";
const $=id=>document.getElementById(id);
const esc=value=>String(value??"").replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
let en=false;
try{en=(new URLSearchParams(location.search).get("lang")||localStorage.getItem("survey-studio.language"))==="en"}catch{}
const t=(th,english)=>en?english:th;
const types=()=>({
  radio:t("เลือกข้อเดียว","Single choice"),check:t("เลือกหลายข้อ","Multiple choice"),select:t("รายการเลื่อนลง","Dropdown"),
  rating:t("คะแนน 1–5","Rating 1–5"),nps:t("คะแนน 0–10","Scale 0–10"),
  short:t("ข้อความสั้น","Short text"),long:t("ข้อความยาว","Paragraph"),number:t("ตัวเลข","Number"),date:t("วันที่","Date")
});
const hasChoices=k=>["radio","check","select"].includes(k);
const isScale=k=>k==="rating"||k==="nps";
const options=q=>hasChoices(q.type)?q.options.map((_,i)=>i):q.type==="rating"?[1,2,3,4,5]:Array.from({length:11},(_,i)=>i);
const empty=v=>v==null||typeof v==="string"&&!v.trim()||Array.isArray(v)&&!v.length;
const label=(q,v)=>Array.isArray(v)?v.map(x=>q.options[x]).join(" · "):hasChoices(q.type)?q.options[v]??"":v??"";
const keyAt=i=>"q"+(i+1);
const size=value=>new TextEncoder().encode(JSON.stringify(value)).length;
const fmt=value=>new Intl.NumberFormat(en?"en-GB":"th-TH",{maximumFractionDigits:2}).format(value);
function icon(name,n=19){
 const paths={
  plus:"M5 12h14M12 5v14", close:"M6 6l12 12M18 6 6 18", down:"M6 9l6 6 6-6", up:"M6 15l6-6 6 6",
  arrow:"M4 12h16M14 6l6 6-6 6",back:"M20 12H4m6-6-6 6 6 6",check:"m4 12 5 5L20 6",
  form:"M5 4h14v17H5zM9 2v4h6V2M9 11h6m-6 5h4",chart:"M5 20V10m7 10V4m7 16v-6",
  copy:"M8 8h12v13H8zM4 16V3h12",bin:"M4 6h16M9 6V3h6v3M6 7l1 14h10l1-14M10 10v7m4-7v7",
  eye:"M2 12Q12-3 22 12 12 27 2 12ZM15 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0",
  export:"M12 3v12m-5-5 5 5 5-5M4 16v5h16v-5",
  refresh:"M4 11a8 8 0 1 1 2 7M4 4v7h7",clock:"M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 7v5l3 2",
  lock:"M5 10h14v11H5ZM8 10V7a4 4 0 0 1 8 0v3M12 14v3",folder:"M3 6h7l2 2h9v12H3ZM3 6V4h7l2 2h7v2",
  menu:"M3 6h18M3 12h18M3 18h18",pencil:"m4 16 13-13 4 4L8 20l-5 1Zm10-10 4 4",
  smile:"M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M8 14q4 5 8 0M9 9h.1m5.9 0h.1",
  shop:"M3 10l3-6h12l3 6q-3 5-6 0-3 5-6 0-3 5-6 0ZM5 13v7h14v-7M10 20v-5h4v5",
  class:"m2 9 10-5 10 5-10 5Zm4 3v5q6 5 12 0v-5m3-2v6", stop:"M5 5h14v14H5Z"
 };
 return `<svg width="${n}" height="${n}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${paths[name]}"/></svg>`;
}
function artwork(success=false){
 return `<svg class="artwork" aria-hidden="true" viewBox="0 0 184 140">
 <path d="M17 106C-1 64 43 24 84 29c40 5 65-22 82 20 18 45-19 77-68 77-39 0-70 7-81-20" fill="currentColor" opacity=".17"/>
 <path d="M13 89Q-8 33 51 48T178 79" fill="none" stroke="currentColor" stroke-dasharray="3 5" stroke-width="1.6"/>
 <g transform="rotate(9 103 68)"><rect x="67" y="18" width="79" height="104" rx="9" fill="#ffbc7c"/><path d="M77 31h34" stroke="#ffdeba" stroke-width="5"/></g>
 <g transform="rotate(-9 82 69)"><rect x="42" y="20" width="84" height="103" rx="9" fill="#183e37"/><rect x="38" y="15" width="84" height="103" rx="9" fill="#fffdf5" stroke="#183e37" stroke-width="2.2"/>
 <path d="M64 16v-4q0-5 5-5h23q5 0 5 5v11H64Z" fill="#76ceb1" stroke="#183e37" stroke-width="2"/>
 <g fill="none" stroke="#183e37" stroke-width="3.3" stroke-linecap="round" stroke-linejoin="round"><path d="M53 36h47M53 45h32"/>
 <path d="m52 63 4 4 8-9m-12 21 4 4 8-9m-12 21 4 4 8-9" stroke="#167258"/><path d="M74 63h29M74 79h26M74 95h17" opacity=".45"/></g></g>
 ${success?'<circle cx="127" cy="89" r="31" fill="#11644b" stroke="#fffdf5" stroke-width="4"/><path d="m113 89 10 10 18-21" fill="none" stroke="#fff" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>':'<g transform="rotate(38 132 80)" stroke="#183e37" stroke-width="2.2" stroke-linejoin="round"><path d="M124 38q0-7 7-7h3q7 0 7 7v67l-8 17-9-17Z" fill="#ff9557"/><path d="M124 47h17M132 47v55"/><path d="m124 105 9 17 8-17Z" fill="#ffe0b7"/><path d="m130 116 3 6 3-6Z" fill="#183e37"/></g>'}
 <path d="m23 18 2 8 8 2-8 2-2 8-2-8-8-2 8-2Zm135 82 2 8 8 2-8 2-2 8-2-8-8-2 8-2Z" fill="#ec804a"/>
 </svg>`;
}
function header(admin,onLanguage){
 document.documentElement.lang=en?"en":"th";
 $("top").innerHTML=`<div class="top-inner"><div class="brand"><span>${icon("form",21)}</span>Survey Studio</div>
 ${admin?`<span class="admin-tag">${t("ผู้จัด","Admin")}</span>`:""}<button id="lang" type="button">${t("EN","ไทย")}</button></div>`;
 $("lang").onclick=()=>{
   en=!en;
   try{localStorage.setItem("survey-studio.language",en?"en":"th")}catch{}
   header(admin,onLanguage);onLanguage();
 };
}
let hideToast;
function notify(text){
 const el=$("toast");clearTimeout(hideToast);
 ($("dialog").open?$("dialog"):document.body).append(el);
 el.textContent=text;el.hidden=false;hideToast=setTimeout(()=>{el.hidden=true},3600);
}
function errorText(error){
 if(error.status===403)return t("เซสชันหมดอายุ กรุณาเปิดลิงก์ใหม่","Session expired. Open a new link.");
 if(error.status===423)return t("โฮสต์พักการบันทึกชั่วคราว ลองใหม่หลังผู้จัดเปิดรับ","The host has paused writes. Please retry when resumed.");
 if(error.status===507)return t("พื้นที่โฮสต์เต็ม กรุณาแจ้งผู้จัด","The host is out of space. Please contact the organizer.");
 if(error.status===413)return t("ข้อมูลยาวเกินไป กรุณาลดความยาว","Too much text. Shorten your answers.");
 return t("เชื่อมต่อไม่ได้ กรุณาตรวจเครือข่ายแล้วลองใหม่","Unable to connect. Check the network and try again.");
}
function field(q,i,a){
 const k=keyAt(i),v=a[k],single=q.type==="radio",multi=q.type==="check";
 const item=(x,optionText)=>`<label class="pick"><input type="${multi?"checkbox":"radio"}" name="${k}" value="${x}" ${(multi?v?.includes(x):v===x)?"checked":""}><span>${esc(optionText)}</span></label>`;
 let control;
 if(single||multi)control=`<div class="choices">${q.options.map((s,n)=>item(n,s)).join("")}</div>`;
 else if(q.type==="select")control=`<select name="${k}"><option value="">${t("เลือกคำตอบ","Choose an answer")}</option>${q.options.map((s,n)=>`<option value="${n}" ${v===n?"selected":""}>${esc(s)}</option>`).join("")}</select>`;
 else if(isScale(q.type))control=`<div class="scale ${q.type}">${options(q).map(n=>item(n,n)).join("")}</div>
   <div class="ends"><span>${esc(q.low||t("น้อยที่สุด","Lowest"))}</span><span>${esc(q.high||t("มากที่สุด","Highest"))}</span></div>`;
 else if(q.type==="long")control=`<textarea name="${k}" rows="4" maxlength="1000" placeholder="${t("พิมพ์คำตอบของคุณ","Write your answer")}">${esc(v)}</textarea>`;
 else control=`<input name="${k}" type="${q.type==="short"?"text":q.type}" ${q.type==="number"?'step="any" min="-1000000000" max="1000000000"':'maxlength="160"'} value="${esc(v)}" placeholder="${t("คำตอบของคุณ","Your answer")}">`;
 return `<fieldset id="field-${k}"><legend><span class="ordinal">${String(i+1).padStart(2,"0")}</span><span>${esc(q.label)}${q.required?'<b class="required"> *</b>':""}</span></legend>
 ${multi?`<small class="subhint">${t("เลือกได้มากกว่าหนึ่งข้อ","Select all that apply")}</small>`:""}
 ${control}${!q.required&&(single||isScale(q.type))?`<button class="clear-value" type="button" data-clear="${k}" ${empty(v)?"hidden":""}>${t("ล้างคำตอบ","Clear choice")}</button>`:""}<small class="field-error" id="error-${k}" role="alert"></small></fieldset>`;
}
function surveyHTML(f,a,preview=false){
 return `<div class="sheet" data-theme="${esc(f.theme)}">
 <div class="cover"><div class="cover-info"><div class="small-meta">${icon("clock",16)} ${f.items.length} ${t("ข้อ",f.items.length===1?"question":"questions")} <i></i> ${t("ประมาณ ","About ")}${Math.max(1,Math.ceil(f.items.reduce((sum,q)=>sum+(q.type==="long"?40:13),0)/60))} ${t("นาที","min")}</div>
 <h1>${esc(f.title)}</h1>${f.intro?`<p>${esc(f.intro)}</p>`:""}</div>${artwork()}</div>
 <div class="progress"><span>${t("ตอบแล้ว","Answered")} <b id="count"></b></span><progress id="progress" value="0" max="${f.items.length}"></progress>${f.items.some(q=>q.required)?`<span><b class="required">*</b> ${t("จำเป็น","Required")}</span>`:""}</div>
 <form id="survey" autocomplete="off" novalidate>${f.items.map((q,i)=>field(q,i,a)).join("")}
 <footer class="send-area"><p id="status" role="alert"></p>
 <button id="send" class="primary">${preview?t("ลองส่งคำตอบ","Test submission"):t("ส่งคำตอบ","Submit response")} ${icon("arrow")}</button>
 <small>${icon("lock",15)} ${preview?t("ตัวอย่างนี้จะไม่บันทึกคำตอบ","Preview only. Responses are not saved."):t("ส่งได้ครั้งเดียวต่อเซสชัน ผู้จัดเก็บคำตอบไว้ที่เครื่องโฮสต์","One response per session. The organizer stores answers on the host.")}</small></footer></form></div>`;
}
function wireForm(f,a,submit){
 const form=$("survey");
 const progress=()=>{
  const n=f.items.filter((q,i)=>!empty(a[keyAt(i)])).length;
  $("progress").value=n;$("count").textContent=n+" / "+f.items.length;
 };
 progress();
 form.querySelectorAll("[data-clear]").forEach(btn=>btn.onclick=()=>{
  const k=btn.dataset.clear,field=$("field-"+k);
  field.querySelectorAll("input").forEach(node=>node.checked=false);
  delete a[k];btn.hidden=true;progress();
  field.querySelector("input").focus({preventScroll:true});
 });
 form.oninput=form.onchange=e=>{
  const node=e.target,k=node.name;
  if(!k)return;
  const q=f.items[Number(k.slice(1))-1];
  let v=node.value;
  if(q.type==="check")v=Array.from($("field-"+k).querySelectorAll(":checked"),el=>Number(el.value));
  else if(v!==""&&(hasChoices(q.type)||isScale(q.type)||q.type==="number"))v=Number(v);
  if(empty(v))delete a[k];else a[k]=v;
  const clear=$("field-"+k).querySelector("[data-clear]");
  if(clear)clear.hidden=empty(v);
  $("error-"+k).textContent="";$("field-"+k).removeAttribute("aria-invalid");
  $("status").textContent="";progress();
 };
 form.onsubmit=e=>{
  e.preventDefault();
  if($("send").disabled)return;
  let first;
  for(const [i,q] of f.items.entries()){
   const k=keyAt(i),el=$("field-"+k);
   const error=q.required&&empty(a[k])?t("กรุณาตอบข้อนี้","Please answer this question."):el.querySelector(":invalid")?t("ตรวจรูปแบบคำตอบอีกครั้ง","Check this answer."):"";
   $("error-"+k).textContent=error;
   if(error){el.setAttribute("aria-invalid","true");first??=el}
  }
  if(first){
    first.querySelector("input,select,textarea")?.focus({preventScroll:true});first.scrollIntoView({block:"center"});return;
  }
  const answers=Object.fromEntries(Object.entries(a).map(([k,x])=>[k,typeof x==="string"?x.trim():x]));
  if(size(answers)>62500){$("status").textContent=t("ข้อความรวมยาวเกินไป กรุณาย่อคำตอบแล้วส่งอีกครั้ง","Your combined answers are too long. Shorten them and try again.");return}
  submit(answers);
 };
}
