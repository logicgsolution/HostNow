// Keep invitations in the host dashboard. The embedded app can request a
// preview, but never receives the room URL or the image containing it.
(() => {
  const dialog = $("shop-print"), paper = $("print-paper");
  let link, revision;
  $("paper-close").onclick=()=>dialog.close();
  $("paper-submit").onclick=()=>{
    if (ANDROID_HOST) location.assign("/_android/print-shop");
    else window.print();
  };
  dialog.onclose=()=>{
    if(link)URL.revokeObjectURL(link);
    link=revision=null;
    paper.replaceChildren();
  };
  document.addEventListener("hostnow:statechange",()=>{
    if(dialog.open && (!state.active || (revision && revision!==state.active.qr_revision)))dialog.close();
  });
  window.addEventListener("message", async event=>{
    const frame=$("gm-frame"), job=event.data, active=state.active;
    if(active?.site_id!=="smart-cafe" || frame.dataset.run!==active.run_id ||
      event.source!==frame.contentWindow || event.origin!==new URL(frame.src).origin ||
      $("gm-view").classList.contains("hidden") || dialog.open)return;
    if(job?.type==="hostnow:order-slip" && typeof job.text==="string"){
      paper.textContent=job.text.slice(0,14000);
    }else if(job?.type==="hostnow:table-qr" && typeof job.table==="string" && job.table.trim() && [...job.table].length<=24){
      if(!canShare()){showToast(t("Connect to Wi-Fi or internet to share table codes.","ใช้ Wi-Fi หรืออินเทอร์เน็ตเพื่อสร้าง QR โต๊ะ"));return}
      const query=new URLSearchParams({run_id:active.run_id,revision:active.qr_revision,table:job.table});
      try{
        const res=await adminFetch("/api/admin/qr.png?"+query);
        if(!res.ok)throw Error();
        const blob=await res.blob();
        if(dialog.open || active.run_id!==state.active?.run_id || active.qr_revision!==state.active.qr_revision || frame.dataset.run!==active.run_id)return;
        revision=active.qr_revision;
        const img=new Image();
        img.alt=t("Join this table","สแกนเพื่อเข้าร่วมโต๊ะ");
        img.src=link=URL.createObjectURL(blob);
        paper.textContent=t("Table ","โต๊ะ ")+job.table;
        paper.append(img,document.createTextNode(t("Valid for the current room link only","ใช้กับลิงก์รอบปัจจุบันเท่านั้น")));
      }catch{showToast(t("Unable to create QR","สร้าง QR ไม่สำเร็จ"));return}
    }else return;
    dialog.showModal();
  });
})();
