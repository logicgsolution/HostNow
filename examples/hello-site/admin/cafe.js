// Shared customer and counter controls. The starter build mirrors this file in admin/.
window.Cafe = (() => {
  const $ = id => document.getElementById(id);
  const esc = v => String(v ?? "").replace(/[<>&"']/g,c=>({"<":"&lt;",">":"&gt;","&":"&amp;",'"':"&quot;","'":"&#39;"}[c]));
  const cash = n => "฿"+Number(n).toLocaleString("en-US");
  let english = false;
  const tr = (th,en) => english ? en : th;
  function language(en) {
    english=en;
    document.documentElement.lang=en?"en":"th";
    for(const el of document.querySelectorAll("[data-en]")){
      el.dataset.th ??= el.textContent;
      el.textContent=tr(el.dataset.th,el.dataset.en);
    }
  }
  const name = item => tr(item.name_th,item.name || item.name_th);
  const desc = item => tr(item.desc_th || "",item.desc || "");
  const photos = new Map();
  const originals = ["latte","americano","matcha","yuzu","croissant","brownie"];
  const categories = {กาแฟ:"Coffee",ชา:"Tea",เบเกอรี:"Bakery",อื่นๆ:"Other"};
  const category = item => item.category || (["latte","americano","yuzu"].includes(item.id)?"กาแฟ":item.id==="matcha"?"ชา":["brownie","croissant"].includes(item.id)?"เบเกอรี":"อื่นๆ");
  const drink = item => item.drink ?? !["brownie","croissant"].includes(item.id);
  const sold = item => item.sold_out || item.stock===0;
  const photo = item => {
    const i=originals.indexOf(item.id);
    if(item.photo) return `<canvas class="photo" data-photo="${esc(item.photo)}" aria-hidden="true"></canvas>`;
    if(i<0) return `<span class="photo letter" aria-hidden="true">${esc(Array.from(name(item))[0])}</span>`;
    return `<span class="photo original p${i}" aria-hidden="true"></span>`;
  };
  async function loadPhoto(id) {
    const row=await HostNow.store.get("menu_photos",{recordId:id});
    const bytes=Uint8Array.from(atob(row.data.jpeg),c=>c.charCodeAt(0));
    return createImageBitmap(new Blob([bytes],{type:"image/jpeg"}));
  }
  async function pictures(parent=document) {
    for(const node of parent.querySelectorAll("canvas[data-photo]")){
      const id=node.dataset.photo;
      try{
        if(!photos.has(id))photos.set(id,loadPhoto(id));
        const image=await photos.get(id);
        node.width=image.width;node.height=image.height;
        node.getContext("2d").drawImage(image,0,0);
        node.dataset.loaded="yes";
      }catch{
        photos.delete(id);
        node.replaceWith(document.createTextNode(tr("โหลดภาพไม่ได้","Image unavailable")));
      }
    }
  }
  function money(cfg,item,line) {
    return item.price + (line.size ? cfg.size_extra??10 : 0) + (line.topping ? cfg.topping_extra??10 : 0);
  }
  function describe(line) {
    const words={"ใหญ่":"Large","หวานน้อย":"Less sweet","หวานปกติ":"Regular sugar","หวานมาก":"Extra sweet","ไม่หวาน":"Unsweetened","ไม่ใส่น้ำแข็ง":"No ice","น้ำแข็งน้อย":"Less ice","แยกน้ำแข็ง":"Ice separately","เพิ่มช็อต":"Extra shot","ไข่มุก":"Pearls"};
    return [line.size,line.sweet,line.ice,line.topping].filter(Boolean).map(v=>tr(v,words[v]||v)).concat(line.memo||[]).filter(Boolean).join(" · ");
  }
  function group(key,title,choices,selected=""){
    return `<fieldset><legend>${title}</legend><div class="choices">${choices.map(([value,label])=>`<label><input type="radio" name="${key}" value="${esc(value)}" ${value===selected?"checked":""}><span>${esc(label)}</span></label>`).join("")}</div></fieldset>`;
  }
  function pick(cfg,item,callback,initial={}) {
    const d=$("item-dialog");
    const extra=(v)=>v?" +"+cash(v):"";
    const price=()=>money(cfg,item,Object.fromEntries(new FormData($("options"))))*Number($("qty").value);
    d.innerHTML=`<form id="options" class="stack">
      <div class="row"><div class="thumb">${photo(item)}</div><div class="grow"><h2>${esc(name(item))}</h2><p>${cash(item.price)}</p></div>
      <button type="button" class="close" aria-label="${tr("ปิด","Close")}" id="close-item">×</button></div>
      ${drink(item)?[
        group("size",tr("ขนาด","Size"),[["",tr("ปกติ","Regular")],["ใหญ่",tr("ใหญ่","Large")+extra(cfg.size_extra??10)]],initial.size),
        group("sweet",tr("ความหวาน","Sweetness"),[["",tr("ตามสูตร","House")],["ไม่หวาน","0%"],["หวานน้อย","50%"],["หวานปกติ","100%"],["หวานมาก","125%"]],initial.sweet),
        group("ice",tr("น้ำแข็ง","Ice"),[["",tr("ปกติ","Regular")],["น้ำแข็งน้อย",tr("น้อย","Less")],["ไม่ใส่น้ำแข็ง",tr("ไม่ใส่","None")],["แยกน้ำแข็ง",tr("แยก","Separate")]],initial.ice),
        group("topping",tr("เพิ่มพิเศษ","Extras"),[["",tr("ไม่เพิ่ม","None")],["เพิ่มช็อต",tr("เพิ่มช็อต","Shot")+extra(cfg.topping_extra??10)],["ไข่มุก",tr("ไข่มุก","Pearls")+extra(cfg.topping_extra??10)]],initial.topping)
      ].join(""):""}
      <label>${tr("หมายเหตุสำหรับรายการนี้","Item note")}<input name="memo" maxlength="80" value="${esc(initial.memo)}"></label>
      <div class="row endbar"><div class="step"><button type="button" id="minus" aria-label="ลด">−</button><output id="qty">${initial.quantity||1}</output><button type="button" id="plus" aria-label="เพิ่ม">+</button></div>
      <button class="primary grow" id="add-line"></button></div></form>`;
    const update=()=> {
      $("minus").disabled=Number($("qty").value)<=1;
      $("plus").disabled=Number($("qty").value)>=99;
      $("add-line").textContent=(initial.id?tr("บันทึก","Save"):tr("เพิ่ม","Add"))+" · "+cash(price());
    };
    $("minus").onclick=()=>{$("qty").value--;update()};
    $("plus").onclick=()=>{$("qty").value++;update()};
    $("options").onchange=update;
    $("options").onsubmit=e=>{
      e.preventDefault();
      const line={id:item.id,quantity:Number($("qty").value),...Object.fromEntries(new FormData(e.target))};
      d.close();callback(line);
    };
    $("close-item").onclick=()=>d.close();
    update();d.showModal();d.scrollTop=0;void pictures(d);
  }
  function quote(cfg,lines){
    let total=0,count=0,valid=lines.length>0 && lines.length<=40;
    const used=new Map();
    const html=lines.map((line,index)=>{
      const item=cfg.items.find(p=>p.id===line.id);
      const n=(used.get(line.id)||0)+line.quantity;used.set(line.id,n);
      const ok=item && !sold(item) && (item.stock==null || n<=item.stock);
      if(!ok)valid=false;
      const sum=item?money(cfg,item,line)*line.quantity:0;
      total+=sum;count+=line.quantity;
      return `<div class="basket-line row"><button type="button" class="grow flat" data-change="${index}" ${!item?"disabled":""}><b>${line.quantity} × ${esc(item?name(item):line.label||tr("ไม่มีเมนู","Removed"))}</b><small>${esc(describe(line))}</small>${ok?"":`<small class="error">${tr("หมดหรือจำนวนไม่พอ","Not available")}</small>`}</button><b>${cash(sum)}</b><button type="button" class="close" data-remove="${index}" aria-label="${tr("ลบ","Remove")}">×</button></div>`;
    }).join("");
    return {total,count,html,valid:valid&&total>0&&total<=100000};
  }
  function basket(box,cfg,cart,render){
    const q=quote(cfg,cart);
    box.innerHTML=q.html;
    box.onclick=e=>{
      const b=e.target.closest("button");if(!b)return;
      if(b.hasAttribute("data-remove")){cart.splice(+b.dataset.remove,1);render();return}
      const i=+b.dataset.change;
      pick(cfg,cfg.items.find(p=>p.id===cart[i].id),line=>{cart[i]=line;render()},cart[i]);
    };
    return q;
  }
  function tableInput(parent,cfg,service,table="") {
    const mode=cfg.table_mode||"optional";
    parent.replaceChildren();
    if(mode==="hidden"||service==="takeaway")return;
    const list=cfg.tables||[],required=mode==="required";
    parent.innerHTML=`<label>${tr("เลขโต๊ะ","Table")}${required?" *":tr(" (ถ้ามี)"," (optional)")}${list.length?
      `<select id="cust-table"><option value="">${tr("เลือกโต๊ะ","Select table")}</option>${list.map(v=>`<option value="${esc(v)}">${esc(v)}</option>`).join("")}</select>`:
      '<input maxlength="24" id="cust-table" autocomplete="off">'}</label>`;
    const control=parent.querySelector("input,select");
    if(parent.id==="call-table")control.id="call-table-number";
    control.required=required;
    control.value=list.length&&!list.includes(table)?"":table;
  }
  function diners(cfg,defaultService,table,customer,note){
    const parent=$("diners");
    parent.innerHTML=group("service",tr("รับสินค้า","Service"),[["dine",tr("ทานที่ร้าน","Dine in")],["takeaway",tr("กลับบ้าน","Takeaway")]],defaultService)+
      `<div id="table-field"></div><label>${tr("ชื่อผู้สั่ง","Name")}<input id="cust-name" value="${esc(customer)}" maxlength="40" required></label><label>${tr("หมายเหตุทั้งออเดอร์","Order note")}<input id="cust-note" value="${esc(note)}" maxlength="160"></label>`;
    tableInput($("table-field"),cfg,defaultService,table);
    parent.onchange=e=>{if(e.target.name==="service")tableInput($("table-field"),cfg,e.target.value,table)};
  }
  const details=()=>({customer_name:$("cust-name").value.trim(),table_no:$("cust-table")?.value.trim()||"",service:document.querySelector('#diners input[name="service"]:checked').value,note:$("cust-note").value.trim()});
  const tableLabel=data=>data.service==="takeaway" || (!data.service && data.table_no==="Takeaway")?tr("กลับบ้าน","Takeaway"):data.table_no?tr("โต๊ะ ","Table ")+data.table_no:tr("ทานที่ร้าน","Dine in");
  function error(e){
    if(e.status===409)return tr("ข้อมูลเปลี่ยนแล้ว กรุณาเปิดรายการล่าสุดและลองอีกครั้ง","Data changed. Reopen and retry.");
    if(e.status===423)return tr("โฮสต์พักรับข้อมูล กรุณาลองใหม่","Host paused. Please try again.");
    if(e.status===429)return tr("ถึงขีดจำกัดการส่ง กรุณาติดต่อพนักงาน","Limit reached. Please contact staff.");
    if(e.status===400)return tr("ตรวจสอบเมนู ราคา จำนวนคงเหลือ และเลขโต๊ะอีกครั้ง","Check items, prices, availability and table.");
    return tr("ยังไม่สำเร็จ กรุณาตรวจการเชื่อมต่อแล้วลองอีกครั้ง","Check your connection and retry.");
  }
  return {$,esc,cash,tr,language,name,desc,category,categories,drink,sold,photo,pictures,pick,quote,basket,tableInput,diners,details,tableLabel,error,describe};
})();
