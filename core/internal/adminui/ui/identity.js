// Uploaded media is resized on the device. The server checks and re-encodes
// the result again. Only the authenticated join page serves the final files.
(()=>{
  const dialog=$("identity"), form=$("identity-form"), fields=$("identity-fields");
  const guest=$("guest-preview"), sign=$("sign-preview"), status=$("brand-status");
  const site=$("brand-site"), welcome=$("brand-welcome"), color=$("brand-accent");
  const colors=["#125a4c","#2d5093","#794587","#a53651","#a8481c"];
  let media={}, editing, revision, dirty=false, busy=false, showSign=false;

  function theme(element,b) {
    const [r,g,blue]=b.accent.slice(1).match(/../g).map(hex=>{
      const c=parseInt(hex,16)/255;
      return c<=0.04045?c/12.92:((c+0.055)/1.055)**2.4;
    });
    element.style.setProperty("--accent",b.accent);
    element.style.setProperty("--ink",r*.2126+g*.7152+blue*.0722>.179?"#000000":"#ffffff");
    element.classList.toggle("banner",b.layout==="banner");
  }
  function artwork(element,src,mime,letter="") {
    if(!src){element.textContent=letter;return;}
    const current=element.querySelector("img");
    if(current && current.dataset.key===mime && current.src.endsWith(src)) return;
    const image=document.createElement("img");
    image.alt="";
    image.dataset.key=mime;
    image.src="data:image/"+mime+";base64,"+src;
    element.replaceChildren(image);
  }
  function mark(element,b) {
    artwork(element,b.logo,"png",Array.from(b.name)[0]||"");
  }
  function qrIdentity(element,b) {
    theme(element,b);
    const logo=document.createElement("div"), name=document.createElement("strong");
    logo.className="brand-mark";
    name.dir="auto";
    name.textContent=b.name;
    mark(logo,b);
    element.replaceChildren(logo,name);
  }
  function draft() {
    const text=id=>$("brand-"+id).value.trim();
    return {name:text("name"),message:text("message"),button:text("button")||(!welcome.checked?t("Enter","เข้าสู่แอป"):""),
      accent:color.value,layout:text("layout"),welcome:welcome.checked,...media};
  }
  function preview() {
    const b=draft();
    $("welcome-fields").hidden=!b.welcome;
    $("brand-button").required=b.welcome;
    $("see-welcome").disabled=!b.welcome;
    guest.hidden=showSign || !b.welcome;
    sign.hidden=!guest.hidden;
    $("see-welcome").setAttribute("aria-pressed",String(!guest.hidden));
    $("see-qr").setAttribute("aria-pressed",String(!sign.hidden));
    $("preview-info").textContent=!b.welcome?t("Guests will go directly to the app.","สแกนแล้วเข้าแอปทันที") :
      guest.hidden?t("Logo and color stay outside the QR.","โลโก้และสีจะอยู่รอบนอก QR") : t("What your guests will see after joining","หน้าที่ผู้เข้าร่วมจะเห็นหลังสแกน");
    for(const el of document.querySelectorAll("[data-clear]")) el.hidden=!media[el.dataset.clear];
    for(const el of document.querySelectorAll("[data-color]")) el.setAttribute("aria-pressed",String(el.dataset.color===b.accent));
    if(guest.hidden) {
      theme(sign,b);
      qrIdentity(sign.querySelector(".qr-identity"),b);
    } else {
      theme(guest,b);
      artwork(guest.querySelector(".brand-cover"),b.cover,"jpeg");
      mark(guest.querySelector(".brand-mark"),b);
      guest.querySelector("h3").textContent=b.name;
      guest.querySelector("p").textContent=b.message;
      guest.querySelector(".example-cta").textContent=b.button;
    }
  }
  function changed() { dirty=true;status.textContent="";preview(); }
  for(const value of colors) {
    const button=document.createElement("button");
    button.type="button";
    button.dataset.color=value;
    button.style.background=value;
    button.setAttribute("aria-label",value);
    button.onclick=()=>{color.value=value;changed();};
    color.before(button);
  }
  fields.oninput=event=>{if(event.target.type!=="file")changed();};
  welcome.onchange=()=>{showSign=!welcome.checked;changed();};
  $("see-welcome").onclick=()=>{showSign=false;preview();};
  $("see-qr").onclick=()=>{showSign=true;preview();};
  $("preview-jump").onclick=()=>{
    const area=dialog.querySelector(".identity-body");
    area.scrollTop=area.scrollTop>area.scrollHeight-area.clientHeight-5?0:area.scrollHeight;
  };

  function lock(value) {
    busy=value;
    site.disabled=$("brand-close").disabled=fields.disabled=value;
    $("brand-save").disabled=$("brand-reset").disabled=value;
  }
  async function loadBrand(id) {
    revision=profile(id).revision;
    editing=id;
    site.value=id;
    dirty=false;
    showSign=false;
    lock(true);
    status.textContent=t("Loading…","กำลังโหลด…");
    try {
      const s=state.sites.find(s=>s.site_id===id);
      const b=await api("/api/admin/brand/"+encodeURIComponent(id));
      $("brand-name").value=b?.name||Array.from(siteDisplayName(s)).slice(0,64).join("");
      $("brand-message").value=b?.message??t("Welcome!","ยินดีต้อนรับ");
      $("brand-button").value=b?.button||t("Enter","เข้าสู่แอป");
      color.value=b?.accent||colors[0];
      $("brand-layout").value=b?.layout||"center";
      welcome.checked=b?.welcome??true;
      media={logo:b?.logo,cover:b?.cover};
      $("brand-reset").hidden=!b;
      status.textContent="";
      preview();
      dialog.querySelector(".identity-body").scrollTop=0;
      dialog.querySelector(".identity-edit").scrollTop=0;
    } catch {
      dialog.close();
      showToast(t("Could not load branding.","โหลดแบรนด์ไม่สำเร็จ"));
    } finally {lock(false);}
  }
  const discard=()=>!dirty || confirmAction({title:t("Discard edits?","ยกเลิกการแก้ไขหรือไม่"),
    message:t("This brand has unsaved changes.","มีการแก้ไขแบรนด์ที่ยังไม่ได้บันทึก"),confirmLabel:t("Discard","ไม่บันทึก")});
  site.onchange=async()=>{
    const id=site.value;
    site.value=editing;
    if(await discard()) await loadBrand(id);
  };
  const close=async()=>{if(!busy && await discard())dialog.close();};
  $("brand-close").onclick=close;
  dialog.oncancel=e=>{e.preventDefault();void close();};
  dialog.onclose=()=>{
    media={};
    dialog.querySelectorAll("img").forEach(img=>img.remove());
  };
  $("brand-open").onclick=$("menu-brand").onclick=()=>{
    const sites=state.sites.filter(s=>s.status==="ready");
    if(!sites.length || state.active) return;
    site.replaceChildren(...sites.map(s=>new Option(siteDisplayName(s),s.site_id)));
    dialog.showModal();
    void loadBrand(sites.some(s=>s.site_id===state.selectedSiteId)?state.selectedSiteId:sites[0].site_id);
  };

  async function persist(reset) {
    if(busy) return;
    if(reset && !await confirmAction({title:t("Reset branding?","คืนค่าแบรนด์หรือไม่"),
      message:t("This removes the logo, cover and welcome page for this app.","โลโก้ รูปปก และหน้าต้อนรับของแอปนี้จะถูกลบ"),
      confirmLabel:t("Reset","คืนค่าเดิม")}))return;
    const b=draft();
    if(!reset && (!b.name || !b.button)) {
      status.textContent=t("Enter a name and button label.","กรอกชื่อและข้อความบนปุ่ม");return;
    }
    if(profile(editing).revision!==revision) {
      status.textContent=t("Brand changed. Reopen this editor.","แบรนด์มีการเปลี่ยนแปลง กรุณาเปิดใหม่");return;
    }
    lock(true);
    status.textContent=t("Saving…","กำลังบันทึก…");
    try {
      await api("/api/admin/brand/"+encodeURIComponent(editing),reset?{method:"DELETE"}:{method:"PUT",json:b});
      dialog.close();
      state.selectedSiteId=editing;
      await fetchState(true);
      showToast(reset?t("Brand reset.","คืนค่าแบรนด์แล้ว"):t("Brand saved.","บันทึกแบรนด์แล้ว"));
    } catch {
      status.textContent=t("Cannot save. Check the images or stop hosting first.","บันทึกไม่ได้ ตรวจรูปภาพหรือหยุดโฮสต์ก่อน");
    } finally {lock(false);}
  }
  form.onsubmit=e=>{e.preventDefault();void persist(false);};
  $("brand-reset").onclick=()=>persist(true);

  async function readImage(file,key) {
    if(file.size>12*1024**2 || !["image/jpeg","image/png"].includes(file.type)) throw Error();
    const url=URL.createObjectURL(file);
    try {
      const img=new Image();
      img.src=url;
      await img.decode();
      const size=key==="logo"?320:1440;
      const scale=Math.min(1,size/Math.max(img.naturalWidth,img.naturalHeight));
      const canvas=document.createElement("canvas");
      canvas.width=Math.max(1,Math.round(img.naturalWidth*scale));
      canvas.height=Math.max(1,Math.round(img.naturalHeight*scale));
      const ctx=canvas.getContext("2d");
      if(key==="cover"){ctx.fillStyle="#fff";ctx.fillRect(0,0,canvas.width,canvas.height);}
      ctx.drawImage(img,0,0,canvas.width,canvas.height);
      return canvas.toDataURL(key==="logo"?"image/png":"image/jpeg",.84).split(",")[1];
    } finally {URL.revokeObjectURL(url);}
  }
  for(const key of ["logo","cover"]) {
    const input=$("upload-"+key);
    dialog.querySelector("[data-pick="+key+"]").onclick=()=>input.click();
    dialog.querySelector("[data-clear="+key+"]").onclick=()=>{delete media[key];changed();};
    input.onchange=async()=>{
      const file=input.files[0];
      if(!file)return;
      lock(true);
      try {
        media[key]=await readImage(file,key);
        if(key==="cover" && welcome.checked) showSign=false;
        changed();
      } catch {status.textContent=t("Choose a JPG or PNG up to 12 MB.","กรุณาเลือกรูป JPG หรือ PNG ไม่เกิน 12 MB");}
      finally {input.value="";lock(false);}
    };
  }

  // Cache artwork by run + profile revision, not by poll, and never allow a
  // late response from the previous app to replace the current identity.
  let current="";
  document.addEventListener("hostnow:statechange",async()=>{
    const id=state.active?.site_id;
    const rev=id && profile(id).revision;
    const key=rev?state.active.run_id+"/"+rev:"";
    if(key===current) return;
    current=key;
    const views=[$("live-identity"),$("full-identity")];
    $("qr-fs-title").hidden=false;
    for(const el of views){
      el.hidden=true;
      el.replaceChildren();
      el.closest(".qr-hero-card,.qr-fullscreen-card").classList.remove("with-brand");
    }
    if(!key)return;
    try {
      const b=await api("/api/admin/brand/"+encodeURIComponent(id));
      if(current!==key || !b)return;
      for(const el of views) {
        qrIdentity(el,b);
        const card=el.closest(".qr-hero-card,.qr-fullscreen-card");
        theme(card,b);
        card.classList.add("with-brand");
        el.hidden=false;
      }
      $("qr-fs-title").hidden=true;
    } catch { if(current===key)current=""; }
  });
})();
