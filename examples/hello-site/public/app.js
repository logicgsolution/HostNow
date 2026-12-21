(() => {
 const {$,esc,cash,tr,name,category,categories,desc,sold,photo,pictures,pick,quote,basket,diners,details,tableLabel,error}=Cafe;
 const {rt,store}=HostNow;
 let cfg,en=false,online=false,busy=false,again=false,cart=[],filter="",tickets=[],calls=[],active,orderKey,callKey,kind,calledTicket;
 let profile={customer_name:"",table_no:new URLSearchParams(location.hash.slice(1)).get("table")||"",service:"dine"};
 const remember=new Set();
  let audioCtx = null;
  let alarmTimer = null;
  let alarmRings = 0;
  let lastAlarmedQueue = "";

  function unlockAudio() {
    try {
      if (!audioCtx) audioCtx = new (window.AudioContext || window.webkitAudioContext)();
      if (audioCtx.state === "suspended") void audioCtx.resume();
    } catch {}
  }

  function playBellOnce() {
    try {
      unlockAudio();
      if (!audioCtx) return;
      const now = audioCtx.currentTime;
      // Pleasant 2-tone cafe service bell (ding-dong)
      const notes = [[880, 0], [1174.66, 0.22]];
      for (const [freq, offset] of notes) {
        const osc = audioCtx.createOscillator();
        const gain = audioCtx.createGain();
        osc.type = "sine";
        osc.frequency.setValueAtTime(freq, now + offset);
        gain.gain.setValueAtTime(0.22, now + offset);
        gain.gain.exponentialRampToValueAtTime(0.001, now + offset + 0.55);
        osc.connect(gain).connect(audioCtx.destination);
        osc.start(now + offset);
        osc.stop(now + offset + 0.58);
      }
      if (navigator.vibrate) navigator.vibrate([220, 120, 220]);
    } catch {}
  }

  function stopReadyAlarm() {
    if (alarmTimer) {
      clearInterval(alarmTimer);
      alarmTimer = null;
    }
    alarmRings = 0;
    $("stop-alarm-btn").hidden=true;
  }

  function startReadyAlarm(queueNo) {
    if (queueNo && lastAlarmedQueue === queueNo) return;
    lastAlarmedQueue = queueNo || "ready";
    stopReadyAlarm();
    $("stop-alarm-btn").hidden=false;
    playBellOnce();
    alarmRings = 1;
    alarmTimer = setInterval(() => {
      if (alarmRings >= 8) {
        stopReadyAlarm();
        return;
      }
      playBellOnce();
      alarmRings++;
    }, 1800);
  }

  document.addEventListener("pointerdown", unlockAudio, { once: true });
  $("stop-alarm-btn")?.addEventListener("click", stopReadyAlarm);

 function signal(){
   $("ws-status").textContent=online?tr("พร้อมรับคำสั่งซื้อ","Connected"):tr("กำลังเชื่อมต่อ…","Reconnecting…");
   if(cfg?.paused)$("ws-status").textContent=tr("พักรับออเดอร์","Orders paused");
 }
 function renderMenu(){
   if(!cfg)return;
   $("shop-name").textContent=cfg.shop_name;
   document.title=cfg.shop_name+" · "+tr("เมนู","Menu");
   $("shop-notice").textContent=["วันนี้รับอะไรดี","สแกนสั่งเครื่องดื่มและขนมได้เลยครับ"].includes(cfg.shop_notice)?tr("วันนี้รับอะไรดี","What would you like?"):cfg.shop_notice;
   $("shop-paused-banner").hidden=!cfg.paused;
   signal();
   $("table-badge").hidden=!profile.table_no||cfg.table_mode==="hidden";
   $("table-badge").textContent=tr("โต๊ะ ","Table ")+profile.table_no;
   const cats=["",...new Set(cfg.items.map(category))];
   if(!cats.includes(filter))filter="";
   $("filters").innerHTML=cats.map(c=>`<button aria-pressed="${c===filter}" data-cat="${esc(c)}">${esc(c?tr(c,categories[c]||c):tr("ทั้งหมด","All"))}</button>`).join("");
   const q=$("search").value.trim().toLowerCase();
   const matches=cfg.items.filter(i=>(!filter||category(i)===filter)&&[i.name,i.name_th,i.desc_th,i.desc].join(" ").toLowerCase().includes(q));
   $("menu-grid").innerHTML=matches.map(i=>`<button class="product" data-id="${esc(i.id)}" ${sold(i)||cfg.paused?"disabled":""}>${photo(i)}<span class="info"><b>${esc(name(i))}</b><small>${esc(desc(i))}</small><span class="row"><b class="grow">${cash(i.price)}</b>${sold(i)?`<small class="error">${tr("หมดแล้ว","Sold out")}</small>`:'<span class="plus">+</span>'}</span></span></button>`).join("")||`<p>${tr("ไม่พบเมนู ลองเปลี่ยนคำค้น","No matching menu items")}</p>`;
   void pictures($("menu-grid"));bar();
 }
 function bar(){
   const q=quote(cfg,cart);
   $("cart-bar").hidden=!cart.length||cfg.paused;
   $("cart-count").textContent=q.count;$("cart-total").textContent=cash(q.total);
 }
 function renderCart(){
   bar();
   if(!cart.length){$("checkout-modal").close();return}
   const q=basket($("checkout-summary"),cfg,cart,renderCart);
   $("checkout-submit").disabled=!q.valid||cfg.paused;
   $("checkout-submit").textContent=tr("ส่งเข้าครัว","Send order")+" · "+cash(q.total);
   $("checkout-status").textContent=!q.valid?tr("ตรวจสอบจำนวน ของหมด หรือยอดสูงสุด 100,000 บาท","Check quantities and order limit"):cfg.paused?tr("พักรับออเดอร์","Orders paused"):"";
 }
 function ticket(){
   const row=tickets.find(r=>r.record_id===active)||tickets.at(-1);
   $("my-ticket").hidden=!row;
   if(!row)return;
   active=row.record_id;
   const d=row.data,s=d.status;
   const select=$("ticket-select");
   select.hidden=tickets.length<2;
   select.replaceChildren(...tickets.map(r=>new Option(r.data.queue_no+" · "+cash(r.data.total),r.record_id)));
   select.value=active;
   $("ticket-no").textContent=d.queue_no;
   $("my-ticket").classList.toggle("ready",s==="ready");
   $("ticket-badge").textContent=({waiting:tr("รอทำ","Waiting"),preparing:tr("กำลังทำ","Preparing"),ready:tr("พร้อมรับแล้ว","Ready for pickup"),done:tr("รับสินค้าแล้ว","Completed"),cancelled:tr("ยกเลิกแล้ว","Cancelled")})[s]+(s==="waiting"&&row.ahead!=null?tr(" · ก่อนหน้าคุณ "+row.ahead+" คิว"," · "+row.ahead+" ahead"):"");
   $("ticket-summary").textContent=d.items_summary;
   $("ticket-extra").textContent=[tableLabel(d),cash(d.total),s==="cancelled"?d.cancel_reason:d.payment?tr("รับชำระแล้ว","Paid"):tr("ยังไม่ได้รับการยืนยันการชำระ","Payment unconfirmed")].filter(Boolean).join(" · ");
   const unpaid=!d.payment&&s!=="cancelled";
   $("pay-qr").hidden=!(unpaid&&cfg.prompt_photo);
   $("ask-bill").hidden=!unpaid;
   if($("pay").open && (!unpaid||$("pay").dataset.total!==String(d.total)))$("pay").close();
   if(s==="ready")startReadyAlarm(d.queue_no);else stopReadyAlarm();
 }
 function services(){
   const b=$("staff-reply-banner");
   b.textContent=calls.filter(r=>r.data.status!=="done").map(({data:d})=>(d.kind==="bill"?tr("ขอเก็บเงิน ","Bill "):tr("เรียกพนักงาน ","Service "))+d.queue_no+" · "+(d.status==="accepted"?tr("พนักงานรับทราบแล้ว","Acknowledged"):tr("บันทึกแล้ว รอพนักงานตอบรับ","Saved, awaiting staff"))).join(" / ");
   b.hidden=!b.textContent;
 }
 async function refresh(){
   if(busy){again=true;return}
   busy=true;
   try {
     const [settings,orders,requests]=await Promise.all(["store_config","orders","service_calls"].map(col=>store.all(col)));
     const latest=settings.at(-1);
     if(!latest)throw Error();
     if(!cfg||latest.updated_at!==cfg._updated){
       const old=cfg;
       cfg={...latest.data,_updated:latest.updated_at};
       if(cfg.table_mode==="hidden" || (cfg.tables?.length && !cfg.tables.includes(profile.table_no)))profile.table_no="";
       renderMenu();
       if(old && $("checkout-modal").open){
         const before=details();
         const was=quote(old,cart);
         diners(cfg,before.service,before.table_no,before.customer_name,before.note);
         renderCart();
         if(was.html!==quote(cfg,cart).html || old.table_mode!==cfg.table_mode || JSON.stringify(old.tables)!==JSON.stringify(cfg.tables)){
           $("checkout-status").textContent=tr("เมนูหรือโต๊ะเปลี่ยนแล้ว กรุณาตรวจตะกร้าอีกครั้ง","Menu or table changed. Review basket again.");
           $("checkout-submit").disabled=true;
         }
       }
       if($("help").open)$("help").close();
       if($("pay").open)$("pay").close();
     }
     tickets=orders;calls=requests;
     for(const row of orders)if(row.data.status==="ready"&&!remember.has(row.record_id)){
       remember.add(row.record_id);active=row.record_id;
     }
     ticket();services();$("connection-note").textContent="";
   }catch{$("connection-note").textContent=tr("ซิงก์ไม่ได้ กำลังลองใหม่","Sync failed. Retrying…")}
   finally{busy=false;if(again){again=false;void refresh()}}
 }
 $("lang-btn").onclick=()=>{
   en=!en;Cafe.language(en);$("lang-btn").textContent=en?"TH":"EN";
   $("search").placeholder=tr("ค้นหาเมนู","Find a drink or pastry");renderMenu();ticket();services();
 };
 $("search").oninput=renderMenu;
 $("filters").onclick=e=>{if(e.target.hasAttribute("data-cat")){filter=e.target.dataset.cat;renderMenu()}};
 $("menu-grid").onclick=e=>{
   const b=e.target.closest("[data-id]");if(!b||b.disabled)return;
   const item=cfg.items.find(i=>i.id===b.dataset.id);
   pick(cfg,item,line=>{cart.push(line);bar()});
 };
 $("checkout-open").onclick=()=>{
   diners(cfg,profile.service,profile.table_no,profile.customer_name,"");
   renderCart();$("checkout-modal").showModal();
 };
 $("checkout-close").onclick=()=>$("checkout-modal").close();
 for(const btn of document.querySelectorAll("[data-close]"))btn.onclick=()=>btn.closest("dialog").close();
 $("ticket-select").onchange=e=>{active=e.target.value;ticket()};
 function keyFor(old,data){
   const signature=JSON.stringify(data);
   return old?.signature===signature?old:{signature,idempotencyKey:HostNow.newKey()};
 }
 $("checkout-form").onsubmit=async e=>{
   e.preventDefault();
   const btn=$("checkout-submit"),q=quote(cfg,cart);
   if(btn.disabled||!q.valid||cfg.paused)return;
   const data={...details(),items:cart,total:q.total};
   if(!data.customer_name || (cfg.table_mode==="required"&&data.service==="dine"&&!data.table_no)){
     $("checkout-status").textContent=tr("กรอกชื่อและตรวจสอบโต๊ะ","Enter name and check table");return;
   }
   orderKey=keyFor(orderKey,data);btn.disabled=true;
   $("checkout-form").inert=true;
   try{
     const receipt=await store.submit("orders",data,orderKey);
     active=receipt.record_id;orderKey=null;cart=[];
     profile={customer_name:data.customer_name,table_no:data.table_no,service:data.service};
     $("cust-note").value="";$("checkout-modal").close();renderMenu();
     $("connection-note").textContent=tr("รับออเดอร์แล้ว กำลังแสดงบัตรคิว","Order received. Loading your ticket…");
     rt.emit("order_placed",{record_id:active});
     await refresh();window.scrollTo(0,0);
   }catch(ex){$("checkout-status").textContent=error(ex);void refresh()}
   finally{btn.disabled=false;$("checkout-form").inert=false}
 };
 function request(type){
   if(!cfg)return;
   kind=type;
   const d=tickets.find(r=>r.record_id===active)?.data;
   calledTicket=d?.queue_no||"";
   $("call-name").value=profile.customer_name||d?.customer_name||"";
   $("help-title").textContent=kind==="bill"?tr("เรียกเก็บเงิน","Ask for bill")+" "+calledTicket:tr("เรียกพนักงาน","Call staff");
   $("call-error").textContent="";
   Cafe.tableInput($("call-table"),cfg,d?.service||profile.service,d?.table_no||profile.table_no);
   $("help").showModal();
 }
 $("call-staff-btn").onclick=()=>request("staff");
 $("ask-bill").onclick=()=>request("bill");
 $("call-form").onsubmit=async e=>{
   e.preventDefault();
   const data={kind,name:$("call-name").value.trim(),table_no:$("call-table").querySelector("input,select")?.value.trim()||"",ticket:calledTicket};
   if(!data.name)return;
   if(calls.some(r=>r.data.kind===kind&&r.data.ticket===calledTicket&&r.data.status!=="done")){
     $("call-error").textContent=tr("มีคำขออยู่แล้ว","Request already pending");return;
   }
   callKey=keyFor(callKey,data);
   $("submit-call").disabled=true;
   try{
     const receipt=await store.submit("service_calls",data,callKey);
     callKey=null;$("help").close();rt.emit("call_staff",{record_id:receipt.record_id});await refresh();window.scrollTo(0,0);
   }catch(ex){$("call-error").textContent=error(ex)}
   finally{$("submit-call").disabled=false}
 };
 $("pay-qr").onclick=()=>{
   const d=tickets.find(r=>r.record_id===active).data;
   $("pay").dataset.total=d.total;
   $("payment-info").innerHTML=`<canvas data-photo="${esc(cfg.prompt_photo)}"></canvas><h2>${cash(d.total)}</h2><p>${esc(cfg.payee)} · ${esc(d.queue_no)}</p>`;
   $("pay").showModal();void pictures($("pay"));
 };
 rt.onStatus(({state})=>{online=state==="connected";signal();if(online)void refresh()});
 for(const type of ["order_status","menu_updated","staff_reply"])rt.on(type,refresh);
 rt.on("queue_updated",p=>{$("serving").hidden=!p.now_serving;$("now-serving-no").textContent=p.now_serving||""});
 rt.connect();void refresh();
 document.addEventListener("visibilitychange",()=>{if(!document.hidden)void refresh()});
 setInterval(()=>{if(!document.hidden)void refresh()},8000);
})();
