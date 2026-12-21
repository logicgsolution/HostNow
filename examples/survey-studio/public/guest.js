"use strict";
let session,current,answers={},attempt,finished=null,sending=false,readNo=0,refreshAfter=false;
function message(title,body,retry=false,done=false){
 $("main").innerHTML=`<section class="message">${artwork(done)}<h1>${esc(title)}</h1><p>${esc(body)}</p>
 ${retry?`<button class="outline" id="retry">${icon("refresh")} ${t("ตรวจอีกครั้ง","Check again")}</button>`:""}</section>`;
 if($("retry"))$("retry").onclick=refresh;
}
function marker(key){return "studio.done."+session.run_id+"."+session.session_id+"."+key}
function render(){
 $("main").removeAttribute("aria-busy");
 if(finished){
  document.title=t("ส่งคำตอบแล้ว","Response saved");
  message(finished.duplicate?t("คุณตอบแบบนี้แล้ว","Already submitted"):t("ส่งคำตอบแล้ว","Response saved"),
    finished.duplicate?t("แบบนี้รับคำตอบครั้งเดียวต่อเซสชัน","One response is accepted per session."):finished.form.thanks||t("ขอบคุณที่แบ่งปันความคิดเห็น","Thank you for your feedback."),false,true);
  return;
 }
 if(!current?.open){
  document.title="Survey Studio";
  message(current?.key?t("ปิดรับคำตอบแล้ว","Responses closed"):t("รอผู้จัดเปิดแบบสอบถาม","Waiting for the organizer"),
    t("เมื่อเปิดรับคำตอบ แบบสอบถามจะปรากฏที่นี่โดยอัตโนมัติ","The form will appear here when the organizer opens it."),true);
  return;
 }
 document.title=current.form.title;
 $("main").innerHTML=surveyHTML(current.form,answers);
 wireForm(current.form,answers,submit);
}
async function refresh(){
 if(sending){refreshAfter=true;return}
 const no=++readNo;
 try{
   session=await HostNow.session();
   const rows=await HostNow.store.all("publication");
   if(no!==readNo)return;
   if(sending){refreshAfter=true;return}
   const next=rows[0]?.data||{open:false};
   if(current&&next.key===current.key&&next.open===current.open&&($("survey")||finished))return;
   if(next.key!==current?.key){answers={};attempt=null;finished=null}
   current=next;
   if(next.open){
    try{if(sessionStorage.getItem(marker(next.key)))finished={form:next.form}}catch{}
   }
   render();
 }catch(e){
   if(no!==readNo)return;
   if($("survey")){notify(errorText(e));return}
   message(t("กำลังรอเชื่อมต่อ","Waiting for a connection"),errorText(e),true);
 }
}
async function submit(values){
 if(sending||!current?.open)return;
 const {key,form}=current,data={key,answers:values},body=JSON.stringify(data);
 if(attempt?.body!==body)attempt={body,idempotencyKey:HostNow.newKey()};
 sending=true;$("survey").querySelectorAll("fieldset,button").forEach(el=>el.disabled=true);
 $("lang").disabled=true;$("status").textContent=t("กำลังบันทึก…","Saving…");
 try{
  await HostNow.store.submit("responses",data,{idempotencyKey:attempt.idempotencyKey});
  finished={form};
  try{sessionStorage.setItem(marker(key),"1")}catch{}
  HostNow.rt.emit("response_saved",{});
 }catch(e){
   if(e.status===429&&e.retryAfter===null)finished={form,duplicate:true};
   else if(e.status===409){refreshAfter=true;$("status").textContent=t("แบบสอบถามนี้ปิดรับแล้ว","This survey has closed.")}
   else $("status").textContent=e.status===400?t("ตรวจคำตอบอีกครั้ง","Check your answers."):errorText(e);
 }finally{
   sending=false;$("lang").disabled=false;
   if(finished){answers={};attempt=null;render();window.scrollTo(0,0)}
   else $("survey")?.querySelectorAll("fieldset,button").forEach(el=>el.disabled=false);
   if(refreshAfter){refreshAfter=false;refresh()}
 }
}
header(false,()=>current?render():refresh());
HostNow.rt.on("survey_update",refresh);
HostNow.rt.onStatus(({state})=>{
 if(state==="connected")refresh();
 if(state==="closed"&&!finished){
   if(sending){refreshAfter=true;return}
   readNo++;current=null;answers={};attempt=null;
   message(t("สิ้นสุดการเชื่อมต่อ","Session ended"),t("สแกน QR ล่าสุดเพื่อเข้าร่วมอีกครั้ง","Scan the latest QR code to rejoin."));
 }
});
document.addEventListener("visibilitychange",()=>{if(!document.hidden)refresh()});
HostNow.rt.connect();
refresh();
