"use strict";
function question(type="radio",label="",opts=[],required=true){
 return {type,label,required,options:opts.length?opts:["",""],low:"",high:""};
}
function templates(){
 const rating=question("rating",t("โดยรวมแล้วคุณพึงพอใจแค่ไหน","How satisfied are you overall?"));
 const note=question("long",t("มีอะไรอยากให้เราปรับปรุงบ้าง","What could we improve?"),[],false);
 return [
  ["plus",t("เริ่มจากหน้าว่าง","Blank survey"),"leaf","",[question()]],
  ["smile",t("ความคิดเห็นหลังจบงาน","Event feedback"),"leaf",t("ขอบคุณที่มาร่วมงาน เล่าประสบการณ์ของคุณให้เราฟังหน่อย","Thank you for joining us. Tell us about your experience."),[
    rating,
    question("check",t("กิจกรรมไหนที่คุณชอบ","Which activities did you enjoy?"),[t("เวทีหลัก","Main stage"),t("เวิร์กช็อป","Workshops"),t("บูธกิจกรรม","Exhibits"),t("พบปะพูดคุย","Networking")]),
    question("radio",t("ถ้าเราจัดอีกครั้ง คุณจะมาร่วมไหม","Would you attend again?"),[t("มาแน่นอน","Yes"),t("ยังไม่แน่ใจ","Maybe"),t("คงไม่ได้มา","No")]),note
  ]],
  ["shop",t("ความพึงพอใจของลูกค้า","Customer satisfaction"),"plum",t("อยากให้ครั้งถัดไปที่คุณแวะมา ดียิ่งขึ้นกว่าเดิม","Help us make your next visit even better."),[
    question("radio",t("วันนี้คุณใช้บริการแบบไหน","How did you order today?"),[t("ที่ร้าน","In store"),t("สั่งกลับบ้าน","Takeaway"),t("เดลิเวอรี","Delivery")]),
    rating,question("nps",t("คุณจะแนะนำร้านเราให้เพื่อนแค่ไหน","How likely are you to recommend us to a friend?")),note
  ]],
  ["class",t("ทบทวนหลังเรียน","Class reflection"),"ink",t("คำตอบของคุณจะช่วยให้เราเตรียมคาบถัดไปได้ดีขึ้น","Your answers will help us plan the next class."),[
    question("rating",t("วันนี้เข้าใจบทเรียนแค่ไหน","How well did you understand today’s lesson?")),
    question("short",t("สิ่งสำคัญที่ได้เรียนรู้วันนี้คืออะไร","What is one thing you learned?")),
    question("long",t("มีเรื่องไหนที่อยากให้ทบทวนอีกครั้ง","What would you like to revisit?"),[],false)
  ]]
 ];
}
function newSurvey(index){
 const [,title,theme,intro,items]=templates()[index];
 return {title:index?title:"",intro,theme,items,thanks:t("ขอบคุณที่สละเวลาให้ความคิดเห็น","Thank you for sharing your feedback."),locked:false};
}
function normalized(d){
 return {title:d.title.trim(),intro:d.intro.trim(),thanks:d.thanks.trim(),theme:d.theme,locked:d.locked,
   items:d.items.map(q=>({type:q.type,label:q.label.trim(),required:q.required,
    ...(hasChoices(q.type)?{options:q.options.map(v=>v.trim())}:{}),
    ...(isScale(q.type)?{low:q.low.trim(),high:q.high.trim()}:{} )}))};
}
// Produce an ordinary local JSON Schema. Choice indexes refer to immutable labels.
function responseSchema(f){
 const properties={},required=[];
 for(const [i,q] of f.items.entries()){
   const k=keyAt(i);
   if(q.required)required.push(k);
   const one={type:"integer",minimum:0,maximum:(q.options?.length||1)-1};
   switch(q.type){
    case "radio":case "select":properties[k]=one;break;
    case "check":properties[k]={type:"array",minItems:1,maxItems:q.options.length,uniqueItems:true,items:one};break;
    case "rating":case "nps":properties[k]={type:"integer",minimum:q.type==="rating"?1:0,maximum:q.type==="rating"?5:10};break;
    case "number":properties[k]={type:"number",minimum:-1000000000,maximum:1000000000};break;
    case "date":properties[k]={type:"string",format:"date",pattern:"^[0-9]{4}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])$"};break;
    default:properties[k]={type:"string",minLength:1,maxLength:q.type==="short"?160:1000,pattern:"\\S"};
   }
 }
 return {type:"object",required:["answers"],properties:{answers:{type:"object",required,properties,additionalProperties:false}}};
}
function validateForm(){
 const f=normalized(draft);
 const fail=(msg,id,i)=>{
   if(i!=null){editing=i;drawEditor()}
   const el=$(id);el?.focus({preventScroll:true});el?.scrollIntoView({block:"center"});notify(msg);
   return false;
 };
 if(!f.title)return fail(t("ตั้งชื่อแบบสอบถามก่อน","Enter a survey title."),"title");
 for(const [i,q] of f.items.entries()){
   if(!q.label)return fail(t("กรุณาใส่คำถามข้อที่ ","Enter question ")+(i+1),"question-label",i);
   if(q.options){
    const seen=new Set();
    for(const [x,v] of q.options.entries()){
      if(!v||seen.has(v.toLowerCase()))return fail(t("กรอกตัวเลือกให้ครบและไม่ซ้ำกัน","Complete all options and remove duplicates."),"opt-"+x,i);
      seen.add(v.toLowerCase());
    }
   }
 }
 if(size(publicationData(f,"x".repeat(36)))>63000)return fail(t("แบบสอบถามยาวเกินไป ลองลดข้อความหรือแบ่งชุด","This survey is too large. Shorten it or split it."),"title");
 return true;
}
function iconButton(act,name,title,disabled=false){
 return `<button type="button" data-action="${act}" class="icon-btn" title="${title}" aria-label="${title}" ${disabled?"disabled":""}>${icon(name,18)}</button>`;
}
function editQuestion(q,i){
 const choices=hasChoices(q.type);
 return `<section class="edit-card" data-index="${i}">
 <div class="question-head"><b class="num">${String(i+1).padStart(2,"0")}</b>
 <select id="question-type" aria-label="${t("ประเภทคำถาม","Question type")}">${Object.entries(types()).map(([k,v])=>`<option value="${k}" ${k===q.type?"selected":""}>${v}</option>`).join("")}</select>
 <div class="row-tools">
 ${iconButton("up","up",t("เลื่อนขึ้น","Move up"),i===0)}${iconButton("down","down",t("เลื่อนลง","Move down"),i===draft.items.length-1)}
 ${iconButton("copy","copy",t("ทำสำเนาข้อนี้","Duplicate question"),draft.items.length>=30)}
 ${iconButton("remove","bin",t("ลบคำถาม","Delete question"),draft.items.length<=1)}</div></div>
 <label class="written">${t("คำถาม","Question")}<input data-prop="label" id="question-label" value="${esc(q.label)}" maxlength="200" placeholder="${t("พิมพ์คำถามที่นี่","Type your question")}"></label>
 ${choices?`<div class="options">${q.options.map((s,n)=>`<div data-opt="${n}"><span>${n+1}</span><input id="opt-${n}" maxlength="100" data-option="${n}" value="${esc(s)}" placeholder="${t("ตัวเลือก","Option")} ${n+1}" aria-label="${t("ตัวเลือก","Option")} ${n+1}">${iconButton("cut","close",t("ลบตัวเลือก","Remove option")+" "+(n+1),q.options.length<=2)}</div>`).join("")}</div>
 <button data-action="option" class="text" ${q.options.length>=12?"disabled":""}>${icon("plus",16)}${t("เพิ่มตัวเลือก","Add option")}</button>`:""}
 ${isScale(q.type)?`<div class="endpoints">${["low","high"].map((k,j)=>`<label>${t("คำกำกับ","Label for")} ${options(q).at(j?-1:0)}<input data-prop="${k}" value="${esc(q[k])}" placeholder="${j?t("มากที่สุด","Highest"):t("น้อยที่สุด","Lowest")}" maxlength="40"></label>`).join("")}</div>`:""}
 <div class="edit-foot"><label class="mandatory"><input type="checkbox" id="required" ${q.required?"checked":""}>${t("จำเป็นต้องตอบ","Required")}</label>
 <button class="text" data-action="fold">${icon("check",16)}${t("เสร็จ","Done")}</button></div>
 </section>`;
}
function drawEditor(){
 const root=$("editor");if(!root)return;
 root.innerHTML=draft.items.map((q,i)=>editing===i?editQuestion(q,i):`<button class="compact" data-index="${i}" data-action="edit"><b class="num">${String(i+1).padStart(2,"0")}</b><span>${esc(q.label||t("ยังไม่ได้ใส่คำถาม","Untitled question"))}${q.required?'<b class="required"> *</b>':""}<small>${types()[q.type]}</small></span>${icon("pencil",17)}</button>`).join("")+
  `<button id="add-question" data-action="add" ${draft.items.length>=30?"disabled":""}>${icon("plus")}${t("เพิ่มคำถาม","Add question")} <small>${draft.items.length}/30</small></button>`;
 root.oninput=e=>{
  const node=e.target,q=draft.items[editing];if(!q)return;
  if(node.dataset.prop)q[node.dataset.prop]=node.value;
  if(node.dataset.option!==undefined)q.options[+node.dataset.option]=node.value;
  if(node.id==="required")q.required=node.checked;
  changed();
 };
 root.onchange=e=>{
  if(e.target.id==="question-type"){draft.items[editing].type=e.target.value;changed();drawEditor();$("question-type").focus({preventScroll:true})}
 };
 root.onclick=e=>{
   const b=e.target.closest("[data-action]");if(!b||b.disabled)return;
   const op=b.dataset.action,i=Number(b.closest("[data-index]")?.dataset.index);
   const items=draft.items,q=items[i];
   let focus="";
   if(op==="edit"){editing=i}
   else if(op==="fold"){editing=-1}
   else{
    if(op==="add"){editing=items.push(question())-1;focus="question-label"}
    if(op==="up"||op==="down"){const j=op==="up"?i-1:i+1;[items[i],items[j]]=[items[j],items[i]];editing=j}
    if(op==="copy"){items.splice(i+1,0,JSON.parse(JSON.stringify(q)));editing=i+1}
    if(op==="remove"){
      return confirmBox(t("ลบคำถามข้อนี้ไหม","Delete this question?"),q.label||types()[q.type],t("ลบคำถาม","Delete question"),()=>{
       items.splice(i,1);editing=Math.min(i,items.length-1);changed();drawEditor();
      },true);
    }
    if(op==="option"){q.options.push("");focus="opt-"+(q.options.length-1)}
    if(op==="cut")q.options.splice(+b.closest("[data-opt]").dataset.opt,1);
    changed();
   }
   drawEditor();
   if(focus)$(focus).focus({preventScroll:true});
   if(op!=="cut")root.querySelector(".edit-card")?.scrollIntoView({block:"nearest"});
 };
}
function settings(){
 return `<section class="settings"><label>${t("ชื่อแบบสอบถาม","Survey title")}<input id="title" class="title-input" maxlength="100" placeholder="${t("ตั้งชื่อแบบสอบถาม","Untitled survey")}" value="${esc(draft.title)}"></label>
 <label>${t("คำแนะนำ","Description")} <small>${t("ไม่บังคับ","Optional")}</small><textarea id="intro" maxlength="600" rows="2" placeholder="${t("แบบสอบถามนี้มีไว้เพื่ออะไร","What is this survey about?")}">${esc(draft.intro)}</textarea></label>
 <div class="themes"><b>${t("สีแบบสอบถาม","Theme")}</b>${[["leaf",t("ใบชา","Leaf")],["ink",t("คราม","Indigo")],["plum",t("พลัม","Plum")]].map(([k,text])=>`<button class="swatch" aria-label="${text}" title="${text}" data-theme="${k}" aria-pressed="${draft.theme===k}">${icon("check",15)}</button>`).join("")}</div>
 </section><div id="editor"></div>
 <label class="thanks">${t("ข้อความหลังส่งคำตอบ","Thank-you message")}<textarea rows="2" maxlength="320" id="thanks">${esc(draft.thanks)}</textarea></label>`;
}
function wireSettings(){
 for(const id of ["title","intro","thanks"])$(id).oninput=()=>{draft[id]=$(id).value;changed()};
 document.querySelectorAll(".swatch").forEach(b=>b.onclick=()=>{
   draft.theme=b.dataset.theme;changed();
   document.querySelectorAll(".swatch").forEach(el=>el.setAttribute("aria-pressed",String(b===el)));
 });
 drawEditor();
}
