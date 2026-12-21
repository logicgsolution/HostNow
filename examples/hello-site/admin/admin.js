(() => {
 const {$,esc,cash,photo,pictures,quote,basket,pick,category,sold,drink,diners,details,tableLabel,error}=Cafe;
 const {store,rt}=HostNow;
 const modal=$("panel");
 const byID=(rows,id)=>rows.find(r=>r.record_id===id);
 let cfg,configID,configStamp,run,orders=[],calls=[],ledger=[],notes=[],tab="queue",filter="open",busy=false,syncing=false,refreshAgain=false,settingsDirty=false;
 const revisions={};
 const stateNames={waiting:"รอทำ",preparing:"กำลังทำ",ready:"พร้อมรับ",done:"ส่งมอบแล้ว",cancelled:"ยกเลิกแล้ว"};
 const paid={cash:"เงินสด",promptpay:"พร้อมเพย์"};
 // A completed ticket from v3 has no reliable settlement information.
 const legacy=d=>!d.service && d.status==="done" && !d.payment;
 const methods=d=>paid[d.payment]||(legacy(d)?"ไม่มีข้อมูลรับเงิน (v3)":"ค้างชำระ");
 const active=r=>!["done","cancelled"].includes(r.data.status);
 const unpaid=r=>!r.data.payment&&r.data.status!=="cancelled"&&!legacy(r.data);
 const sum=(rows,fn=r=>r.data.total)=>rows.reduce((n,r)=>n+fn(r),0);
 const pad=n=>String(n).padStart(2,"0");
 const date=iso=>{const d=iso?new Date(iso):new Date();return d.getFullYear()+"-"+pad(d.getMonth()+1)+"-"+pad(d.getDate())};
 const time=iso=>new Date(iso).toLocaleTimeString("th-TH",{hour:"2-digit",minute:"2-digit"});
 const button=(action,label,id="",cls="")=>`<button type="button" class="${cls}" data-action="${action}" data-id="${esc(id)}">${esc(label)}</button>`;
 const row=(l,r)=>`<div class="row line"><div class="grow">${l}</div><b>${r}</b></div>`;
 const metric=(l,v)=>`<div><small>${l}</small><strong>${v}</strong></div>`;
 const empty=text=>`<div class="empty">${text}</div>`;
 const fail=e=>e.user||error(e);
 const invalid=user=>Object.assign(new Error(user),{user});
 function message(text){$("status").textContent=text;clearTimeout(message.timer);message.timer=setTimeout(()=>$("status").textContent="",5400)}
 function chime(){
   try{
     const audio=chime.audio??=new AudioContext();
     if(audio.state==="suspended")void audio.resume();
     const osc=audio.createOscillator(),gain=audio.createGain();
     gain.gain.value=.075;gain.gain.exponentialRampToValueAtTime(.001,audio.currentTime+.3);
     osc.frequency.value=850;osc.connect(gain).connect(audio.destination);osc.start();osc.stop(audio.currentTime+.32);
   }catch{}
 }
 function choose(target){
   if(!cfg)return;
   tab=target;
   for(const b of $("nav").children){
     b.setAttribute("aria-pressed",b.dataset.tab===tab);
     $("tab-"+b.dataset.tab).hidden=b.dataset.tab!==tab;
   }
   render();window.scrollTo(0,0);
 }
 function open(title,content,save,label="บันทึก"){
   modal.innerHTML=`<form id="panel-form" class="stack"><div class="row"><h2 class="grow">${esc(title)}</h2>${button("close","×","","close")}</div>${content}<p id="panel-error" role="alert" class="error"></p>${save?`<button class="primary" id="confirm" type="submit">${esc(label)}</button>`:""}</form>`;
   $("panel-form").onsubmit=e=>{
     e.preventDefault();
     if(save)void act(async()=>{await save();modal.close()});
   };
   if(!modal.open)modal.showModal();
   modal.scrollTop=0;
 }
 async function act(fn){
   if(busy)return;
   busy=true;
   document.querySelector("main").inert=true;
   const box=modal.open?modal:$("shop-form");
   box.inert=true;
   $("sync-status").textContent="";
   try{await fn()}
   catch(e){
     if(modal.open){$("panel-error").textContent=fail(e);$("panel-error").scrollIntoView({block:"nearest"})}
     else {$("sync-status").textContent=fail(e);$("sync-status").scrollIntoView({block:"nearest"})}
   }finally{
     busy=false;
     while(syncing)await new Promise(resolve=>setTimeout(resolve,35));
     await sync(true);
     document.querySelector("main").inert=false;box.inert=false;
   }
 }
 modal.oncancel=e=>{if(busy)e.preventDefault()};
 function refreshSettings(){
   if(settingsDirty)return;
   $("inp-shop-name").value=cfg.shop_name;
   $("inp-shop-notice").value=cfg.shop_notice||"";
   $("table-mode").value=cfg.table_mode||"optional";
   $("table-list").value=(cfg.tables||[]).join(", ");
   $("table-options").hidden=$("table-mode").value==="hidden";
   $("size-price").value=cfg.size_extra??10;$("extra-price").value=cfg.topping_extra??10;
   $("payee").value=cfg.payee||"";$("prompt-photo").value="";$("clear-qr").checked=false;
   $("prompt-preview").innerHTML=cfg.prompt_photo?`<canvas data-photo="${esc(cfg.prompt_photo)}"></canvas>`:"";
   void pictures($("prompt-preview"));
 }
 function render(){
   if(!cfg)return;
   $("adm-title").textContent=cfg.shop_name;
   $("toggle-pause-btn").disabled=false;
   $("toggle-pause-btn").textContent=cfg.paused?"เปิดรับต่อ":"พักรับ";
   $("toggle-pause-btn").classList.toggle("warn",cfg.paused);
   $("counter").disabled=cfg.paused;
   $("staff-calls-list").innerHTML=calls.filter(r=>r.data.status!=="done").map(({record_id:id,data:d})=>
    `<div class="notice row wrap"><b class="grow">${d.kind==="bill"?"เรียกเก็บเงิน":"เรียกพนักงาน"} · ${esc([d.table_no?"โต๊ะ "+d.table_no:"",d.name,d.ticket].filter(Boolean).join(" · "))}</b>${button("respond",d.status==="waiting"?"ตอบรับ":"เสร็จแล้ว",id)}</div>`).join("");
   if(tab==="queue")kitchen();
   if(tab==="tables")showTables();
   if(tab==="menu")showMenu();
   if(tab==="notes")reports();
 }
 async function readQueue(collection,rows,force){
   const page=await store.get(collection,{limit:50,since:revisions[collection],retryTransient:true});
   if(page.unchanged)return rows;
   if(page.next_cursor)page.records.push(...await store.all(collection,{cursor:page.next_cursor}));
   revisions[collection]=page.revision;
   return page.records;
 }
 async function sync(force=false){
   if(syncing||busy){refreshAgain=true;return}
   syncing=true;
   try{
     const [setting]=await store.all("store_config");
     if(!setting)throw invalid("ไม่พบข้อมูลร้าน");
     const changed=setting.updated_at!==configStamp;
     const [next,requests]=await Promise.all([readQueue("orders",orders,force),readQueue("service_calls",calls,force)]);
     if(busy){delete revisions.orders;delete revisions.service_calls;refreshAgain=true;return}
     if(force||changed||next!==orders||requests!==calls){
       if(cfg&&(next.length>orders.length||requests.length>calls.length))chime();
       cfg=setting.data;configID=setting.record_id;configStamp=setting.updated_at;
       orders=next;calls=requests;
       if(changed||force)refreshSettings();
       render();
     }
     const ready=orders.filter(r=>r.data.status==="ready").sort((a,b)=>Date.parse(b.updated_at)-Date.parse(a.updated_at))[0];
     rt.emit("queue_updated",{now_serving:ready?.data.queue_no||""});
     if($("sync-status").dataset.retry==="1"){$("sync-status").textContent="";delete $("sync-status").dataset.retry}
   }catch(e){
     for(const k in revisions)delete revisions[k];
     $("sync-status").textContent="ซิงก์ไม่ได้ ระบบจะลองใหม่";$("sync-status").dataset.retry="1";
   }finally{
     syncing=false;
     if(refreshAgain&&!busy){refreshAgain=false;await sync(true)}
   }
 }
 async function config(next){
   await store.set("store_config",next,{recordId:configID});
   rt.emit("menu_updated",{});
 }
 function card(r){
   const d=r.data,s=d.status,id=r.record_id;
   const next={waiting:["preparing","รับทำ"],preparing:["ready","เรียกคิว"],ready:["done","ส่งมอบ"]}[s];
   const items=d.items.every(x=>x.label)?d.items.map(x=>`<div class="row"><b>${x.quantity}×</b><div class="grow">${esc(x.label)}<small>${esc(Cafe.describe(x))}</small></div></div>`).join(""):esc(d.items_summary);
   const payment=s==="cancelled"?esc(d.cancel_reason):legacy(d)?methods(d):d.payment?`<small>รับแล้ว · ${methods(d)}</small>`:button("pay","รับเงิน",id,"collect");
   return `<article class="box order status-${s}">
   <div class="row"><b class="number grow">${esc(d.queue_no)}</b><small>${time(r.created_at)}</small><span class="badge">${stateNames[s]}</span></div>
   <h3>${esc(d.customer_name)} · ${esc(tableLabel(d))}</h3>
   <div class="items">${items}</div>
   ${d.note?`<div class="notice">${esc(d.note)}</div>`:""}
   <div class="row money"><b class="grow">${cash(d.total)}</b>${payment}</div>
   <div class="row">${next?button(next[0],next[1],id,"primary grow"):""}${button("detail","ดูบิล",id,next?"":"grow")}</div></article>`;
 }
 function kitchen(){
   const modes={open:"ในครัว",waiting:"รอทำ",preparing:"กำลังทำ",ready:"พร้อมรับ",due:"ค้างชำระ",done:"ส่งมอบแล้ว",cancelled:"ยกเลิก",all:"ทั้งหมด"};
   const visible=r=>active(r)||r.run_id===run||unpaid(r);
   const match=(r,f)=>f==="all"||f==="open"&&active(r)||f==="due"&&unpaid(r)||r.data.status===f;
   const q=$("find").value.trim().toLowerCase();
   const list=orders.filter(visible);
   $("filters").innerHTML=Object.entries(modes).map(([key,title])=>`<button aria-pressed="${filter===key}" data-filter="${key}">${title} ${list.filter(r=>match(r,key)).length}</button>`).join("");
   const selected=list.filter(r=>match(r,filter)&&[r.data.customer_name,r.data.queue_no,tableLabel(r.data)].join(" ").toLowerCase().includes(q));
   if(["done","cancelled","all"].includes(filter))selected.reverse();
   $("order-list").innerHTML=selected.map(card).join("")||empty(q?"ไม่พบออเดอร์ที่ค้นหา":filter==="open"?"ครัวว่าง พร้อมรับออเดอร์ใหม่":"ยังไม่มีรายการในสถานะนี้");
 }
 async function update(r,extra){
   const d=r.data;
   await store.set("orders",{from:d.status,revision:d.revision||0,...extra},{recordId:r.record_id});
   if(r.run_id===run)rt.sendTo(r.session_id,"order_status",{record_id:r.record_id});
   if(extra.status==="ready")rt.emit("queue_called",{queue_no:d.queue_no});
   message("บันทึก "+d.queue_no+" แล้ว");
 }
 function detail(r){
   const d=r.data,id=r.record_id;
   open("บิล "+d.queue_no,`<p>${esc(d.customer_name)} · ${esc(tableLabel(d))}<br>${date(r.created_at)} · ${time(r.created_at)} · ${stateNames[d.status]}</p><b>${esc(d.items_summary)}</b><p>${esc(d.note)}</p>${row(d.status==="cancelled"?"ยกเลิกแล้ว":methods(d),cash(d.total))}
   ${unpaid(r)?button("pay","บันทึกรับเงิน",id,"primary"):""}
   ${unpaid(r)&&d.status==="waiting"?button("edit-order","แก้ไขออเดอร์",id):""}
   ${button("print",d.payment?"พิมพ์ใบเสร็จ":"พิมพ์ใบออเดอร์",id)}
   ${active(r)&&!d.payment?button("cancel","ยกเลิกออเดอร์",id,"danger"):""}`);
 }
 function payment(r){
   const d=r.data;
   open("รับเงิน "+d.queue_no,`<h1>${cash(d.total)}</h1><p>${esc(d.customer_name)} · ${esc(tableLabel(d))}</p><p>${esc(d.items_summary)}</p>
    <label>ช่องทางชำระ<select id="method"><option value="cash">เงินสด</option><option value="promptpay">พร้อมเพย์</option></select></label>
    <label id="tender">เงินที่รับมา (บาท)<input id="received" type="number" min="${d.total}" value="${d.total}" required><b id="change">เงินทอน ฿0</b></label>
    <div id="bank" hidden>${cfg.prompt_photo?`<canvas data-photo="${esc(cfg.prompt_photo)}"></canvas><p>${esc(cfg.payee)}</p>`:""}<p class="notice">ตรวจเงินเข้าบัญชีของร้านให้ตรงกับยอดก่อนยืนยัน</p></div>
    <label class="row"><input type="checkbox" id="verified" required>ตรวจสอบแล้วว่าได้รับเงินจริง</label>`,
    async()=>{await update(r,{action:"pay",method:$("method").value})},"ยืนยันรับเงิน");
   $("received").oninput=()=>{$("change").textContent="เงินทอน "+cash(Math.max(0,Number($("received").value)-d.total));$("verified").checked=false};
   $("method").onchange=()=>{
     const cashMode=$("method").value==="cash";
     $("tender").hidden=$("received").disabled=!cashMode;
     $("bank").hidden=cashMode;$("verified").checked=false;
     if(!cashMode)void pictures($("bank"));
   };
 }
 function counter(record,table=""){
   const d=record?.data;
   const cart=(d?.items||[]).map(({label,unit,reserved,...line})=>line);
   const menu=structuredClone(cfg);
   for(const line of d?.items||[]){
     const p=menu.items.find(i=>i.id===line.id);
     if(p?.stock!=null&&line.reserved)p.stock+=line.quantity;
   }
   const key=HostNow.newKey();
   open(d?"แก้ไข "+d.queue_no:"รับออเดอร์ที่เคาน์เตอร์",`<select id="product" aria-label="เพิ่มสินค้า"><option value="">+ เลือกเมนู</option>${menu.items.filter(i=>!sold(i)).map(i=>`<option value="${esc(i.id)}">${esc(i.name_th)} · ${cash(i.price)}</option>`).join("")}</select><div id="counter-basket"></div><div class="stack" id="diners"></div>`,async()=>{
     const q=quote(menu,cart);if(!q.valid)throw invalid("ตรวจสอบจำนวนสินค้าและราคา");
     const data={...details(),total:q.total,items:cart};
     if(d)await update(record,{action:"edit",...data});
     else {await store.set("orders",data,{idempotencyKey:key});message("ส่งเข้าครัวแล้ว");filter="open";$("find").value="";choose("queue")}
   });
   const refresh=()=>{
     const q=basket($("counter-basket"),menu,cart,refresh);
     $("confirm").textContent=(d?"บันทึกการแก้ไข":"ส่งเข้าครัว")+" · "+cash(q.total);
     $("confirm").disabled=!q.valid;
   };
   diners(menu,d?.service||(d?.table_no==="Takeaway"?"takeaway":"dine"),d?.table_no||table,d?.customer_name||"หน้าร้าน",d?.note||"");
   $("product").onchange=e=>{
     const item=menu.items.find(i=>i.id===e.target.value);
     e.target.value="";if(item)pick(menu,item,line=>{cart.push(line);refresh()});
   };
   refresh();
 }
 function showTables(){
   const list=orders.filter(r=>(active(r)||unpaid(r))&&r.data.table_no&&tableLabel(r.data)!=="กลับบ้าน");
   const tables=new Set([...(cfg.tables||[]),...list.map(r=>r.data.table_no)]);
   const disabled=cfg.table_mode==="hidden";
   $("tables-hint").textContent=disabled?"ซ่อนช่องเลขโต๊ะอยู่ เปิดได้ในตั้งค่าร้าน":"โต๊ะว่างเมื่อส่งมอบและรับเงินครบแล้ว QR ใช้กับลิงก์ของรอบปัจจุบันเท่านั้น";
   $("tables").innerHTML=disabled?"":Array.from(tables,t=>{
     const group=list.filter(r=>r.data.table_no===t);
     return `<article class="box stack"><div class="row"><h3 class="grow">โต๊ะ ${esc(t)}</h3><span class="badge">${group.length?"กำลังใช้":"ว่าง"}</span></div>
     ${group.map(r=>button("detail",r.data.queue_no+" · "+cash(r.data.total)+" · "+methods(r.data),r.record_id)).join("")}
     <b>ค้างชำระ ${cash(sum(group.filter(unpaid)))}</b><div class="row wrap">${button("table-order","+ รับออเดอร์",t)}${(!cfg.tables?.length||cfg.tables.includes(t))?button("qr","QR โต๊ะ",t):""}</div></article>`;
   }).join("")||empty("กำหนดรายชื่อโต๊ะในตั้งค่าร้าน หรือรอออเดอร์ที่ระบุเลขโต๊ะ");
 }
 async function upload(file,qr=false){
   if(!file||!["image/jpeg","image/png"].includes(file.type)||file.size>12*1024*1024)throw invalid("เลือกภาพ JPG หรือ PNG ไม่เกิน 12 MB");
   const image=await createImageBitmap(file).catch(()=>null);
   if(!image)throw invalid("ไม่สามารถเปิดรูปนี้ได้");
   try{
     const c=document.createElement("canvas");
     let jpeg="";
     for(const size of [700,530,410,330,260]){
       const scale=Math.min(1,size/Math.max(image.width,image.height));
       c.width=Math.max(1,Math.round(image.width*scale));c.height=Math.max(1,Math.round(image.height*scale));
       const g=c.getContext("2d");
       g.fillStyle="#fff";g.fillRect(0,0,c.width,c.height);g.drawImage(image,0,0,c.width,c.height);
       jpeg=c.toDataURL("image/jpeg",qr?.94:.8).split(",")[1];
       if(jpeg.length<=62000)break;
     }
     if(!jpeg||jpeg.length>62000)throw invalid("รูปละเอียดเกินไป ลองใช้รูปอื่น");
     return (await store.set("menu_photos",{jpeg})).record_id;
   }finally{image.close()}
 }
 const costs=()=>ledger.filter(r=>r.data.kind==="cost");
 function showMenu(){
   const low=cfg.items.filter(i=>i.stock!=null&&i.stock<=(i.low??3));
   $("low-status").textContent=low.length?"ใกล้หมดหรือหมดแล้ว · "+low.map(p=>p.name_th+" ("+p.stock+")").join(", "):"กำหนดจำนวนคงเหลือเพื่อให้ร้านตัดสต็อกเมื่อมีออเดอร์";
   $("menu-admin-list").innerHTML=cfg.items.map(i=>`<article class="box row wrap"><div class="thumb">${photo(i)}</div>
     <div class="grow"><b>${esc(i.name_th)} · ${cash(i.price)}</b><small>${esc(category(i))} · ${i.stock==null?"ไม่นับสต็อก":"เหลือ "+i.stock} ${sold(i)?"· หมด":""}</small></div>
     <div class="row">${button("toggle",i.sold_out?"เปิดขาย":"ตั้งหมด",i.id)}${button("item","แก้ไข",i.id)}</div></article>`).join("");
   void pictures($("menu-admin-list"));
 }
 function editMenu(i){
   const item=i||{id:"item-"+Date.now(),name_th:"",name:"",drink:true};
   const cost=costs().filter(r=>r.data.item===item.id).at(-1)?.data.cost;
   const version=cfg.stock_version;
   open(i?"แก้ไขเมนู":"เพิ่มเมนู",`<label>ชื่อเมนู<input id="item-th" value="${esc(item.name_th)}" required maxlength="80"></label>
   <label>ชื่อภาษาอังกฤษ<input id="item-en" value="${esc(item.name)}" maxlength="80"></label>
   <label>คำอธิบาย<input id="desc" value="${esc(item.desc_th)}" maxlength="120"></label>
   <label>หมวดหมู่<input id="category" list="categories" value="${i?esc(category(i)):""}" maxlength="30" required></label>
   <datalist id="categories">${Array.from(new Set(cfg.items.map(category)),v=>`<option value="${esc(v)}"></option>`).join("")}</datalist>
   <label class="row"><input type="checkbox" id="drink" ${drink(item)?"checked":""}>มีตัวเลือกเครื่องดื่ม</label>
   <div class="pair"><label>ราคาขาย<input type="number" id="price" value="${esc(item.price)}" min="1" max="100000" required></label>
   <label>ต้นทุนต่อชิ้น<input id="cost" type="number" min="0" max="100000" value="${esc(cost)}"></label>
   <label>จำนวนคงเหลือ<input id="stock" type="number" min="0" max="999999" value="${esc(item.stock)}"></label>
   <label>เตือนเมื่อเหลือ<input id="low" type="number" min="0" max="100000" value="${item.low??3}"></label></div>
   <small>เว้นจำนวนคงเหลือว่างถ้าไม่ต้องนับสต็อก ต้นทุนใช้ประเมินกำไรในหน้ารายงานเท่านั้น</small>
   <label>ภาพเมนู<input type="file" id="photo" accept="image/jpeg,image/png"></label>
   ${item.photo?'<label class="row"><input type="checkbox" id="clear-photo">นำรูปออก</label>':""}
   ${i?button("delete","ลบเมนูนี้",item.id,"danger"):""}`,async()=>{
     if(cfg.stock_version!==version)throw invalid("มีการเปลี่ยนยอดคงเหลือ กรุณาเปิดเมนูใหม่");
     const th=$("item-th").value.trim();
     const next={...item,name_th:th,name:$("item-en").value.trim()||th,label:th,desc_th:$("desc").value.trim(),
       category:$("category").value.trim(),drink:$("drink").checked,low:Number($("low").value||3),price:Number($("price").value),sold_out:item.sold_out||false};
     if(!th||!next.category)throw invalid("กรุณาระบุชื่อและหมวดหมู่");
     if(item.desc_th!==next.desc_th)next.desc=next.desc_th;
     if($("stock").value!=="")next.stock=Number($("stock").value);else delete next.stock;
     if($("clear-photo")?.checked)delete next.photo;
     else if($("photo").files.length)next.photo=await upload($("photo").files[0]);
     const items=i?cfg.items.map(p=>p.id===item.id?next:p):[...cfg.items,next];
     await config({...cfg,items});
     const amount=$("cost").value;
     if(amount!==""&&Number(amount)!==cost){
       await store.set("shop_log",{kind:"cost",cost:Number(amount),item:item.id});
       ledger=await store.all("shop_log");
     }
     message("บันทึกเมนูแล้ว");
   });
 }
 $("shop-form").oninput=()=>settingsDirty=true;
 $("table-mode").onchange=()=>{$("table-options").hidden=$("table-mode").value==="hidden"};
 $("shop-form").onsubmit=e=>{
   e.preventDefault();
   void act(async()=>{
     const tables=[...new Set($("table-list").value.split(/[,\n]/).map(s=>s.trim()).filter(Boolean))];
     if(tables.length>100||tables.some(v=>v.length>24))throw invalid("กำหนดได้ไม่เกิน 100 โต๊ะ ชื่อละ 24 ตัวอักษร");
     const next={...cfg,shop_name:$("inp-shop-name").value.trim(),shop_notice:$("inp-shop-notice").value.trim(),table_mode:$("table-mode").value,tables,
       size_extra:Number($("size-price").value),topping_extra:Number($("extra-price").value),payee:$("payee").value.trim()};
     if($("clear-qr").checked)delete next.prompt_photo;
     else if($("prompt-photo").files.length)next.prompt_photo=await upload($("prompt-photo").files[0],true);
     if(next.prompt_photo&&!next.payee)throw invalid("กรุณาระบุชื่อผู้รับพร้อมเพย์");
     await config(next);settingsDirty=false;message("บันทึกการตั้งค่าร้านแล้ว");window.scrollTo(0,0);
   });
 };
 const settlements=()=>orders.filter(r=>r.data.payment&&r.data.paid_at&&r.data.status!=="cancelled");
 function shiftTotals(opening,closing){
   const rows=settlements().filter(r=>Date.parse(r.data.paid_at)>=Date.parse(opening.created_at)&&(!closing||Date.parse(r.data.paid_at)<Date.parse(closing.created_at)));
   const cashPaid=sum(rows.filter(r=>r.data.payment==="cash"));
   return {cashPaid,bank:sum(rows)-cashPaid,expected:opening.data.cash+cashPaid};
 }
 function reports(){
   const chosen=$("report-date").value;
   const today=orders.filter(r=>date(r.created_at)===chosen);
   const earned=settlements().filter(r=>date(r.data.paid_at)===chosen);
   const received=sum(earned);
   const cashPaid=sum(earned.filter(r=>r.data.payment==="cash"));
   const items=new Map(),hours=new Map(),history=costs().reverse();
   let spend=0,unknown=0;
   for(const r of earned){
     for(const p of r.data.items){
       const label=p.label||cfg.items.find(i=>i.id===p.id)?.name_th||p.id;
       items.set(label,(items.get(label)||0)+p.quantity);
       const rate=history.find(c=>c.data.item===p.id&&Date.parse(c.created_at)<=Date.parse(r.data.paid_at));
       if(rate)spend+=rate.data.cost*p.quantity;else unknown+=p.quantity;
     }
     const hour=new Date(r.created_at).getHours();
     hours.set(hour,(hours.get(hour)||0)+1);
   }
   const rank=map=>[...map].sort((a,b)=>b[1]-a[1]).slice(0,5);
   $("daily").innerHTML=metric("รับเงินจริง",cash(received))+metric("เงินสด",cash(cashPaid))+metric("พร้อมเพย์",cash(received-cashPaid))+
   metric("ค้างชำระจากออเดอร์วันนี้",cash(sum(today.filter(unpaid))))+metric("ออเดอร์ / ยกเลิก",today.length+" / "+today.filter(r=>r.data.status==="cancelled").length)+
   metric("ต้นทุนสินค้า",cash(spend))+metric("กำไรขั้นต้นโดยประมาณ",unknown?"—":cash(received-spend));
   $("popular").innerHTML=(unknown?`<p class="notice">ขาดต้นทุน ${unknown} ชิ้น จึงยังไม่สรุปกำไร</p>`:"")+
     (rank(items).map(([k,n])=>row(esc(k),n+" ชิ้น")).join("")||empty("ยังไม่มีรายการรับเงิน"))+
     rank(hours).map(([h,n])=>row(pad(h)+".00 – "+pad(h)+".59 น.",n+" บิล")).join("")+
     "<small>เมนูและชั่วโมงสั่งอิงบิลที่รับเงินในวันที่เลือก คิดต้นทุนต่อชิ้น ณ วันที่รับชำระ ยังไม่รวมต้นทุนท็อปปิงและค่าใช้จ่ายอื่น</small>";
   const entries=ledger.filter(r=>r.data.kind==="open").reverse();
   const current=entries.find(r=>!ledger.some(c=>c.data.shift===r.record_id));
   $("shifts").innerHTML=(current?button("shift","ปิดกะ",current.record_id,"primary"):button("shift","เปิดกะ","","primary"))+
     entries.map(start=>{
       const stop=ledger.find(c=>c.data.shift===start.record_id),v=shiftTotals(start,stop);
       return row(`${date(start.created_at)} · ${time(start.created_at)} – ${stop?time(stop.created_at):"เปิดอยู่"}<small>เงินตั้งต้น ${cash(start.data.cash)} · สด ${cash(v.cashPaid)} · โอน ${cash(v.bank)}</small>`,stop?"ต่าง "+cash(stop.data.cash-v.expected):"ควรมี "+cash(v.expected));
     }).join("");
   $("history").innerHTML=orders.filter(r=>date(r.created_at)===chosen||date(r.data.paid_at||r.created_at)===chosen).reverse().map(r=>
     row(`<b>${esc(r.data.queue_no)} · ${esc(r.data.customer_name)}</b><small>${stateNames[r.data.status]} · ${r.data.status==="cancelled"?"—":methods(r.data)} · ${cash(r.data.total)}</small>`,button("detail","ดูบิล",r.record_id))).join("")||empty("ไม่มีรายการในวันที่เลือก");
   $("note-list").innerHTML=[...notes].reverse().map(r=>row(esc(r.data.text),time(r.created_at))).join("");
 }
 function shift(id){
   const opening=byID(ledger,id);
   const expected=opening?shiftTotals(opening).expected:0;
   open(opening?"ปิดกะ":"เปิดกะ",`${opening?row("เงินสดที่ควรมี",cash(expected)):""}<label>${opening?"เงินสดที่นับได้":"เงินสดตั้งต้น"}<input type="number" id="shift-cash" required min="0" max="100000000"></label>`,async()=>{
     const fresh=await store.all("shop_log");
     if(fresh.length!==ledger.length){ledger=fresh;throw invalid("ข้อมูลเปลี่ยนแล้ว กรุณาตรวจสอบกะอีกครั้ง")}
     const data={kind:opening?"close":"open",cash:Number($("shift-cash").value)};
     if(opening)data.shift=id;
     await store.set("shop_log",data);ledger=await store.all("shop_log");
   });
 }
 function exportSales(){
   if(new URLSearchParams(location.search).get("host")==="android"){
     parent.postMessage({type:"hostnow:open-export",collection:"orders"},"*");return
   }
   const day=$("report-date").value;
   const rows=orders.filter(r=>date(r.created_at)===day||r.data.paid_at&&date(r.data.paid_at)===day);
   const fields=[["Order","Created","Queue","Customer","Items","Status","Value_THB","Method","Paid","Received_today_THB"],
   ...rows.map(({record_id,created_at,data:d})=>[record_id,created_at,d.queue_no,d.customer_name,d.items_summary,d.status,d.total,d.payment,d.paid_at,d.paid_at&&date(d.paid_at)===day?d.total:0])];
   const safe=v=>{const s=String(v??"");return '"'+(/^\s*[=+\-@]|^[\t\r\n]/.test(s)?"'":"")+s.replaceAll('"','""')+'"'};
   const file=new Blob(["\uFEFF"+fields.map(line=>line.map(safe).join(",")).join("\r\n")],{type:"text/csv;charset=utf-8"});
   const a=document.createElement("a");a.href=URL.createObjectURL(file);a.download="cafe-"+day+".csv";a.click();setTimeout(()=>URL.revokeObjectURL(a.href),3000);
 }
 function printTicket(r){
   const d=r.data;
   const text=[cfg.shop_name,d.payment?"ใบเสร็จรับเงิน":"ใบออเดอร์",date(r.created_at)+" "+time(r.created_at),d.queue_no+" · "+tableLabel(d),d.customer_name,
     d.items.every(i=>i.unit)?d.items.map(i=>i.quantity+" × "+i.label+" "+Cafe.describe(i)+"   "+cash(i.unit*i.quantity)).join("\n"):d.items_summary,d.note,
     "รวม "+cash(d.total),d.status==="cancelled"?"ยกเลิกแล้ว":methods(d),d.payment?"รับเงิน "+date(d.paid_at)+" "+time(d.paid_at):""].filter(Boolean).join("\n");
   parent.postMessage({type:"hostnow:order-slip",text},"*");
 }
 $("report-date").value=date();$("report-date").onchange=reports;
 $("export-sales-csv").onclick=exportSales;
 if(new URLSearchParams(location.search).get("host")==="android")$("export-sales-csv").textContent="ส่งออกทุกรอบ";
 $("note-form").onsubmit=e=>{e.preventDefault();void act(async()=>{
   const text=$("note-input").value.trim();if(!text)return;
   await store.set("kitchen_notes",{text});$("note-input").value="";notes=await store.all("kitchen_notes");
 })};
 $("toggle-pause-btn").onclick=()=>act(()=>config({...cfg,paused:!cfg.paused}));
 $("counter").onclick=()=>counter();
 $("refresh-orders").onclick=()=>sync(true);
 $("find").oninput=kitchen;$("new-menu").onclick=()=>editMenu();
 document.addEventListener("click",e=>{
   const b=e.target.closest("button");
   if(!b||busy||!cfg)return;
   const {action,id,tab:target,filter:f}=b.dataset;
   if(target){choose(target);return}
   if(f){filter=f;kitchen();return}
   if(!action)return;
   const r=byID(orders,id),item=cfg.items.find(i=>i.id===id);
   switch(action){
     case "close":modal.close();break;
     case "detail":detail(r);break;
     case "print":printTicket(r);break;
     case "edit-order":counter(r);break;
     case "pay":payment(r);break;
     case "table-order":counter(null,id);break;
     case "qr":parent.postMessage({type:"hostnow:table-qr",table:id},"*");break;
     case "shift":shift(id);break;
     case "item":editMenu(item);break;
     case "toggle":void act(()=>config({...cfg,items:cfg.items.map(i=>i.id===id?{...i,sold_out:!i.sold_out}:i)}));break;
     case "delete":
       open("ลบ "+item.name_th+"?","<p>ประวัติออเดอร์ที่สั่งไปแล้วจะยังอยู่</p>",async()=>{
         if(cfg.items.length<=1)throw invalid("ต้องเหลืออย่างน้อยหนึ่งเมนู");
         if(orders.some(o=>active(o)&&o.data.items.some(i=>i.id===id)))throw invalid("ยังมีออเดอร์ที่ใช้เมนูนี้");
         await config({...cfg,items:cfg.items.filter(i=>i.id!==id)});
       },"ยืนยันการลบ");break;
     case "cancel":
       open("ยกเลิก "+r.data.queue_no+"?",`<p>${esc(r.data.customer_name)} · ${cash(r.data.total)}</p><p>${esc(r.data.items_summary)}</p><p class="notice">เมื่อยืนยันจะคืนจำนวนสินค้าเข้าสต็อกและปิดออเดอร์นี้</p><label>เหตุผล<input id="reason" required maxlength="150"></label>`,()=>update(r,{status:"cancelled",reason:$("reason").value.trim()}),"ยืนยันยกเลิกออเดอร์");break;
     case "ready":case "preparing":case "done":void act(()=>update(r,{status:action}));break;
     case "respond":void act(async()=>{
       const q=byID(calls,id),from=q.data.status;
       await store.set("service_calls",{from,status:from==="waiting"?"accepted":"done"},{recordId:id});
       if(q.run_id===run)rt.sendTo(q.session_id,"staff_reply",{record_id:id});
     });break;
   }
 });
 async function start(){
   try{
     run=(await HostNow.session()).run_id;
     [ledger,notes]=await Promise.all(["shop_log","kitchen_notes"].map(k=>store.all(k)));
     await sync(true);rt.connect();
     setInterval(()=>{if(!document.hidden)void sync()},5500);
   }catch{$("sync-status").textContent="กำลังลองเปิดครัวอีกครั้ง";setTimeout(start,5000)}
 }
 rt.onStatus(({state})=>{$("adm-ws").textContent=state==="connected"?"ครัวออนไลน์":"กำลังเชื่อมต่อ…"});
 for(const type of ["order_placed","call_staff"])rt.on(type,()=>void sync());
 document.addEventListener("visibilitychange",()=>{if(!document.hidden&&run)void sync()});
 void start();
})();
