// This guide uses the normal start flow, including preflight and public-link consent.
// Only an explicit click on Start hosting can launch an app.
(() => {
  let guiding=window.hostNowFirstLaunch, chosen=null, route=null, joining=null;
  const page=$("home-page"), choices=$("intro-choices");
  let path="try", imported=null;
  const paths=$("intro-paths");
  const apps=[
    ["smart-cafe",()=>t("Take an order from a table","ลองรับออเดอร์จากโต๊ะ")],
    ["live-presence",()=>t("Chat, vote and play a quiz","แชท โหวต และแข่งตอบคำถาม")],
    ["survey-studio",()=>t("Make a survey and collect replies","สร้างแบบสอบถามและรับคำตอบ")],
    ["moon-village",()=>t("Deal secret roles to your friends","แจกบทบาทลับในเกมหมาป่า")]
  ];
  function finish(){
    guiding=false;
    path="try";
    chosen=route=joining=null;
    $("intro").hidden=$("intro-join").hidden=true;
    page.classList.remove("guiding");
  }
  function renderGuide(){
    if(example.open && example.lang!==uiLanguage) showPicture(picture);
    if(!guiding) return;
    if(state.active){
      if(chosen!==state.active.site_id || joining && joining!==state.active.run_id) return finish();
      joining=state.active.run_id;
      $("intro-join").hidden=false;
      $("intro-tip").textContent="3 / 3 · "+(canShare()
        ? state.active.mode==="lan"
          ? t("Use another phone on the same Wi-Fi to scan this QR.","ใช้มือถืออีกเครื่องที่ต่อ Wi-Fi เดียวกันสแกน QR นี้")
          : t("Invite a guest you trust to scan this QR.","ให้คนที่คุณต้องการเชิญสแกน QR นี้")
        : state.active.local_only && !state.active.auto_lan
          ? t("Tap Open as Guest below. For a QR, stop and choose Wi-Fi.","กดเปิดแบบคนทั่วไปด้านล่าง ถ้าต้องการ QR ให้หยุดโฮสต์แล้วเลือก Wi-Fi")
          : t("Wait for the connection before sharing the QR.","รอให้เชื่อมต่อสำเร็จก่อนแชร์ QR"));
      return;
    }
    if(joining || state.recovery.length || pendingShortcut) return finish();
    if(!state.connected && $("intro").hidden) return;
    const ready=id=>state.sites.find(s=>s.site_id===id && s.status==="ready");
    const available=apps.filter(([id])=>ready(id));
    // Upgraded libraries may contain only imported apps.
    if(!available.length) {
      for(const site of state.sites.filter(s=>s.status==="ready").slice(0,4)){
        available.push([site.site_id,()=>appKind(site)[1]]);
      }
    }
    if(imported && ready(imported) && !available.some(([id])=>id===imported)){
      available.unshift([imported,()=>t("Recently imported","เพิ่งนำเข้า")]);
    }
    if(!available.length && path==="try") path="import";
    if(chosen && (!ready(chosen)||chosen!==state.selectedSiteId)) chosen=route=null;
    const busy=!state.connected||state.importing||state.pendingPreviewId||state.starting;
    page.classList.add("guiding");
    $("intro").hidden=false;
    paths.hidden=!!chosen;
    const creating=path==="create", importing=path==="import";
    for(const b of paths.children){
      b.setAttribute("aria-pressed",String(b.dataset.path===path));
      b.disabled=!!busy || (b.dataset.path==="try"&&!available.length);
    }
    $("intro-create").hidden=!creating;
    $("intro-import").hidden=!importing;
    choices.hidden=creating||importing;
    $("intro-controls").hidden=!chosen;
    $("intro-prompt").disabled=$("intro-pick").disabled=!!busy;
    $("intro-skip").disabled=$("intro-back").disabled=state.starting;
    if(creating||importing){
      $("intro-progress").textContent=t("Getting started","แนะนำการใช้งาน");
      $("intro-heading").textContent=creating?t("Create your own Mini App","สร้าง Mini App ของคุณ"):t("Bring your app to HostNow","นำแอปเข้า HostNow");
      $("intro-info").textContent=creating
        ? t("Start with an idea. The guide turns it into a prompt for your AI. You can also follow the file guide to code it yourself.","เริ่มจากไอเดีย คู่มือจะช่วยเรียบเรียงโจทย์เป็นพรอมป์ต์สำหรับ AI หรือดูโครงสร้างไฟล์เพื่อเขียนเองได้")
        : t("Choosing a file opens a review. You decide whether to install it.","เลือกไฟล์เพื่อดูผลตรวจก่อน คุณยังเปลี่ยนใจได้จนกว่าจะกดอนุมัติ");
      $("intro-question").textContent=creating?t("From idea to app file","จากไอเดียถึงไฟล์แอป"):t("Before you start hosting","ก่อนเปิดโฮสต์");
      $("intro-art").dataset.scene=creating?"form":"package";
      return;
    }
    $("intro-progress").textContent=(chosen?"2":"1")+" / 3   ·   "+t("Your first host","เริ่มโฮสต์ครั้งแรก");
    $("intro-heading").textContent=chosen?appLabel(ready(chosen)):t("Host an app from this device","เปิดแอปให้คนอื่นใช้จากเครื่องคุณ");
    $("intro-info").textContent=chosen
      ? t("Only one app runs at a time. Start when you’re ready to let people in.","เปิดโฮสต์ได้ครั้งละหนึ่งแอป กดเปิดโฮสต์เมื่อพร้อมให้คนเข้าร่วม")
      : t("Your phone or computer runs the app. Others scan a QR code and join in their browser, with nothing to install.","มือถือหรือคอมพิวเตอร์ของคุณเป็นโฮสต์ คนอื่นแค่สแกน QR แล้วเปิดในเบราว์เซอร์ได้เลย ไม่ต้องติดตั้งแอป");
    $("intro-question").textContent=chosen?t("How will people join?","เข้าร่วมด้วยวิธีไหน"):t("Pick an app to try","เลือกแอปที่อยากลอง");
    $("intro-art").dataset.scene=chosen?appKind(ready(chosen))[0]:"live";
    $("intro-start").disabled=$("hostnow-btn").disabled || !route || route==="tunnel"&&!state.health.tunnel_available;
    const list=chosen?[
      ["lan",art.icon("wifi"),t("Same Wi-Fi","Wi-Fi เดียวกัน"),state.health.private_ip?t("Scan a QR on this network or hotspot","สแกน QR ผ่านเครือข่ายหรือฮอตสปอตเดียวกัน"):t("Shares automatically when LAN is available","จะแชร์อัตโนมัติเมื่อพบ LAN")],
      ["local",art.icon("local"),t("This device only","ทดลองในเครื่องนี้"),t("Private preview without a QR code","ลองใช้คนเดียว ไม่มี QR ให้เครื่องอื่น")],
      ["tunnel",art.icon("globe"),t("Internet","อินเทอร์เน็ต"),state.health.tunnel_available?t("Public Cloudflare link · confirmation required","ลิงก์สาธารณะผ่าน Cloudflare ต้องยืนยันอีกครั้ง"):t("Requires cloudflared","ต้องติดตั้ง cloudflared ก่อน")]
    ]:available.map(([id,desc])=>[id,art.tile(id,ready(id).type),appLabel(ready(id)),desc()]);
    const signature=JSON.stringify([list,chosen,!!busy,!!state.health.tunnel_available]);
    if(signature!==choices.signature){
      choices.signature=signature;
      choices.innerHTML=list.map(([id,icon,name,info])=>
        '<button type="button" data-choice="'+escapeHTML(id)+'" '+(busy||chosen&&id==="tunnel"&&!state.health.tunnel_available?"disabled":"")+'>'+
        icon+'<span><b>'+escapeHTML(name)+'</b><small>'+escapeHTML(info)+'</small></span>'+art.icon(chosen?"check":"right")+'</button>').join("");
    }
    if(chosen) for(const b of choices.children) b.setAttribute("aria-pressed",String(b.dataset.choice===route));
  }
  function step(){
    setLibrary(false);
    renderGuide();
    $("intro-heading").focus({preventScroll:true});
  }
  // A picture guide only. No file selection, staging, guest sessions or host calls.
  const example=$("import-example");
  const figures=example.querySelectorAll("figure");
  let picture=0;
  function showPicture(index){
    if(example.lang!==uiLanguage) {
      example.lang=uiLanguage;
      $("example-check").src=t("/assets/lesson-check-en.png","/assets/lesson-check-th.png");
      $("example-survey").src=t("/assets/lesson-survey.png","/assets/lesson-survey-th.png");
    }
    picture=index;
    figures.forEach((figure,i)=>figure.hidden=i!==index);
    $("example-count").textContent=(index+1)+" / "+figures.length;
    $("example-prev").disabled=index===0;
    $("example-next").textContent=index===figures.length-1?t("Done","ดูจบแล้ว"):t("Next","ถัดไป");
    example.querySelector(".example-pages").scrollTop=0;
  }
  $("intro-example").onclick=()=>{
    showPicture(0);
    example.showModal();
  };
  $("example-prev").onclick=()=>showPicture(picture-1);
  $("example-next").onclick=()=>picture===figures.length-1?example.close():showPicture(picture+1);
  function changePath(value){
    path=value;
    chosen=route=null;
    step();
  }
  paths.onclick=e=>{
    const button=e.target.closest("button");
    if(button&&!button.disabled)changePath(button.dataset.path);
  };
  $("intro-prompt").onclick=()=>$("subapp-guide-open").click();
  $("intro-to-import").onclick=()=>changePath("import");
  $("intro-pick").onclick=()=>$("import-btn").click();
  document.addEventListener("hostnow:review-end",({detail})=>{
    if(!guiding || state.active) return;
    if(!detail?.committed || !detail.installedFile) return renderGuide();
    imported=detail.installedFile;
    if(!state.sites.some(s=>s.site_id===imported && s.status==="ready"))return;
    path="try";
    chosen=imported;
    route="local";
    step();
  });
  choices.onclick=e=>{
    const btn=e.target.closest("button");
    if(!btn || btn.disabled) return;
    const id=btn.dataset.choice;
    if(chosen){
      route=id;
      renderGuide();
      return;
    }
    chosen=id;
    selectApp(id);
    route=id===imported?"local":state.health.private_ip?"lan":"local";
    step();
  };
  $("intro-start").onclick=()=>{
    if(!route || chosen!==state.selectedSiteId || $("hostnow-btn").disabled) return;
    state.mode=route==="tunnel"?"tunnel":"lan";
    selectAddress(route==="local"?"127.0.0.1":"");
    renderLANSelector();
    void prepareStart();
  };
  $("intro-back").onclick=()=>{chosen=route=null;step()};
  $("intro-replay").onclick=()=>{
    if(state.starting||state.active)return;
    if(state.recovery.length){
      return showToast(t("Resolve interrupted runs first.","จัดการรอบที่ค้างก่อนเริ่มคำแนะนำ"));
    }
    guiding=true;
    changePath("try");
  };
  $("intro-skip").onclick=async()=>{
    finish();
    ($("hostnow-btn").disabled?$("import-btn"):$("hostnow-btn")).focus({preventScroll:true});
    try {await api("/api/admin/introduction",{method:"PUT"})}
    catch {showToast(t("Could not save. The guide may appear again.","บันทึกไม่ได้ อาจเห็นคำแนะนำอีกครั้ง"))}
  };
  $("open-site-btn").addEventListener("click",()=>{if(joining)finish()});
  $("intro-done").onclick=finish;
  document.addEventListener("hostnow:shortcut",finish);
  document.addEventListener("hostnow:select",finish);
  document.addEventListener("hostnow:statechange",renderGuide);
  if(state.connected) renderGuide();
})();
