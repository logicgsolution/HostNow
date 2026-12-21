"use strict";
// Completed pages are immutable. Re-read only the final, partial page on refresh.
let savedRows=[],responseCursor=0,tail=[],reading=null,refreshTimer;
let reportView="summary",rowIndex=0;
function readResponses(){
 if(reading)return reading;
 reading=(async()=>{
   const newRows=[];
   let cursor=responseCursor;
   for(;;){
    const page=await HostNow.store.get("responses",{limit:50,cursor,retryTransient:true});
    if(!page.next_cursor){
      savedRows=savedRows.concat(newRows);tail=page.records;responseCursor=cursor;return;
    }
    if(page.next_cursor<=cursor)throw Error("Cursor");
    newRows.push(...page.records);cursor=page.next_cursor;
   }
 })().finally(()=>reading=null);
 return reading;
}
function scheduleResults(){
 if(refreshTimer)return;
 refreshTimer=setTimeout(async()=>{
  // An event may arrive after the in-flight query took its snapshot.
  if(reading)await reading.catch(()=>{});
  refreshTimer=null;
  refreshResults(false);
 },850);
}
async function refreshResults(manual){
 if(document.hidden&&!manual)return;
 try{
  await readResponses();
  if(!$("library"))return;
  drawLibrary();
  if($("report")&&(manual||Number($("result-count").textContent)!==responses().length))drawReport();
  if(manual)notify(t("อัปเดตผลแล้ว","Results updated"));
 }catch(e){notify(errorText(e))}
}
function responses(){
 return savedRows.concat(tail).filter(r=>r.data.key===selected&&r.data.answers);
}
function timeText(r){
 return new Date(r.created_at).toLocaleString(en?"en-GB":"th-TH",{year:"numeric",day:"numeric",month:"short",hour:"2-digit",minute:"2-digit"});
}
function summaryHTML(rows){
 return draft.items.map((q,i)=>{
  const k=keyAt(i),values=rows.map(r=>r.data.answers[k]).filter(v=>!empty(v));
  let html="";
  if(isScale(q.type)||q.type==="number"){
    const avg=values.reduce((sum,v)=>sum+v,0)/values.length;
    html=`<p class="average">${t("เฉลี่ย","Average")} <strong>${values.length?fmt(avg):"–"}</strong>${isScale(q.type)?" / "+(q.type==="rating"?5:10):""}</p>`;
  }
  if(isScale(q.type)||hasChoices(q.type)){
   const counts=options(q).map(()=>0);
   const opts=options(q);
   for(const v of values)for(const n of [].concat(v))counts[opts.indexOf(n)]++;
   html+=`<div class="bars">${opts.map((v,j)=>{
    const pct=values.length?counts[j]*100/values.length:0;
    return `<div class="bar-row"><span>${esc(label(q,v))}</span><b>${counts[j]} · ${fmt(pct)}%</b>
      <progress value="${counts[j]}" max="${values.length||1}"></progress></div>`;
   }).join("")}</div>`;
   if(q.type==="check")html+=`<small>${t("เลือกได้หลายข้อ ผลรวมอาจเกิน 100%","Multiple selections can total more than 100%.")}</small>`;
  }else{
   html+=`<div class="verbatim">${values.slice().reverse().map(v=>`<p>${esc(v)}</p>`).join("")}</div>`;
  }
  return `<section class="answer-card"><small>${i+1} / ${draft.items.length} · ${t("ตอบ","Answered")} ${values.length} / ${rows.length}</small><h3>${esc(q.label)}</h3>${html}</section>`;
 }).join("");
}
function oneHTML(rows){
 rowIndex=Math.max(0,Math.min(rowIndex,rows.length-1));
 const row=rows[rowIndex];
 return `<section class="answer-card"><div class="record-nav">
 <button class="outline" id="prev" ${rowIndex===0?"disabled":""}>${icon("back")}</button><b>${rowIndex+1} / ${rows.length}</b>
 <button class="outline" id="next" ${rowIndex===rows.length-1?"disabled":""}>${icon("arrow")}</button></div>
 <small>${esc(timeText(row))}</small>${draft.items.map((q,i)=>`<div class="individual"><b>${i+1}. ${esc(q.label)}</b><p>${esc(label(q,row.data.answers[keyAt(i)]))||"—"}</p></div>`).join("")}</section>`;
}
function csvCell(x){
 const value=String(x??"");
 const safe=typeof x==="string"&&/^[\s\uFEFF]*[=+@-]/.test(value)?"'"+value:value;
 return '"'+safe.replaceAll('"','""')+'"';
}
function csvText(f,rows){
 const header=[t("ส่งเมื่อ (UTC)","Submitted (UTC)"),...f.items.map((q,i)=>(i+1)+". "+q.label)];
 return "\ufeff"+[header,...rows.map(r=>[r.created_at,...f.items.map((q,i)=>label(q,r.data.answers[keyAt(i)]))])]
   .map(row=>row.map(csvCell).join(",")).join("\r\n")+"\r\n";
}
function exportResponses(){
 if(new URLSearchParams(location.search).get("host")==="android"){
  // WebView uses the trusted HostNow document picker for stored data.
  modal(t("ส่งออกคำตอบ","Export responses"),`<div class="confirm">
   <p>${t("คัดลอก CSV ของแบบนี้พร้อมหัวข้อคำถาม หรือเปิดจัดการข้อมูลเพื่อบันทึกข้อมูลดิบของทุกแบบในรอบที่เลือก","Copy this survey with question headers, or use Manage data for raw records from all surveys in the selected runs.")}</p>
   <div class="controls"><button id="raw" class="outline">${t("จัดการข้อมูล","Manage data")}</button>
   <button id="copy-csv" class="primary">${t("คัดลอก CSV","Copy CSV")}</button></div>
   <textarea hidden readonly id="csv-text" rows="5" aria-label="CSV"></textarea></div>`);
  $("raw").onclick=()=>{
   $("dialog").close();
   parent.postMessage({type:"hostnow:open-export",collection:"responses"},"*");
  };
  $("copy-csv").onclick=()=>{
   const area=$("csv-text");
   area.value=csvText(draft,responses()).slice(1);area.hidden=false;area.focus();area.select();
   try{if(document.execCommand("copy")){$("dialog").close();notify(t("คัดลอก CSV แล้ว","CSV copied"));return}}catch{}
   notify(t("เลือกและคัดลอกข้อความในช่องด้านล่าง","Select and copy the text below."));
  };
  return;
 }
 const data=csvText(draft,responses()),link=document.createElement("a");
 link.href=URL.createObjectURL(new Blob([data],{type:"text/csv;charset=utf-8"}));
 link.download="survey-"+selected.slice(0,8)+"-"+new Date().toISOString().slice(0,10)+".csv";
 document.body.append(link);link.click();link.remove();
 setTimeout(()=>URL.revokeObjectURL(link.href),60000);
}
function drawReport(){
 const rows=responses(),n=rows.length;
 $("report").innerHTML=`<section class="results-head">
 <div><small>${t("คำตอบทั้งหมด","Responses")}</small><strong id="result-count">${n}</strong></div>
 <div class="controls"><button id="refresh" class="outline" aria-label="${t("อัปเดต","Refresh")}">${icon("refresh",17)}</button>
 <button class="outline" id="csv" ${n?"":"disabled"}>${icon("export",17)} CSV</button></div></section>
 ${n?`<div class="switcher"><button id="summary" aria-pressed="${reportView==="summary"}">${t("ภาพรวม","Summary")}</button><button id="individual" aria-pressed="${reportView==="one"}">${t("ทีละคำตอบ","Individual")}</button></div>
 ${reportView==="summary"?summaryHTML(rows):oneHTML(rows)}`:
 `<div class="no-results">${artwork()}<h3>${t("ยังไม่มีคำตอบ","No responses yet")}</h3><p>${t("เปิดรับคำตอบแล้วแชร์ QR จากแดชบอร์ด HostNow","Open the survey and share the QR from HostNow.")}</p></div>`}`;
 $("csv").onclick=exportResponses;
 $("refresh").onclick=()=>refreshResults(true);
 if(!n)return;
 $("summary").onclick=()=>{reportView="summary";drawReport()};
 $("individual").onclick=()=>{reportView="one";rowIndex=n-1;drawReport()};
 if($("prev")){
   $("prev").onclick=()=>{rowIndex--;drawReport()};
   $("next").onclick=()=>{rowIndex++;drawReport()};
 }
}
