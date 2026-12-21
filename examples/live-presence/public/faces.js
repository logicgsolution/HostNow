// Original characters. Only fixed SVG fragments go into this sprite.
const Faces = (() => {
  const ink="#292643", cream="#fff9e7", pink="#ff9a9b";
  const c=(x,y,r,fill=ink,sw=0)=>`<circle cx="${x}" cy="${y}" r="${r}" fill="${fill}" stroke-width="${sw}"/>`;
  const e=(x,y,w,h,fill,sw=0)=>`<ellipse cx="${x}" cy="${y}" rx="${w}" ry="${h}" fill="${fill}" stroke-width="${sw}"/>`;
  const p=(d,fill="none",sw=2)=>`<path d="${d}" fill="${fill}" stroke-width="${sw}"/>`;
  const ears=(fill,r=8,y=21,x=16)=>[x,64-x].map(n=>c(n,y,r,fill,2)+c(n,y,r*.5,pink)).join("");
  const head=(fill)=>e(32,36,22,19,fill,2);
  const stripe=(fill)=>p("M25 18l2 7m5-8v8m7-7-2 7", "none",3).replace('d=','stroke="'+fill+'" d=');
  const cat=(f)=>p("M12 32 11 11Q11 8 25 18Q32 16 39 18Q53 8 53 11L52 32C65 63-1 63 12 32Z",f)+p("M15 17l6 5-6 4M49 17l-6 5 6 4",pink,0);
  const leaf=p("M32 19Q30 5 44 7Q42 18 32 17Q20 18 19 8Q31 6 32 19Z","#60c783");
  const petal=(n,r,y,size,col)=>Array.from({length:n},(_,i)=>`<g transform="rotate(${i*360/n} 32 ${y})">${c(32,y-r,size,col,2)}</g>`).join("");
  const faces=[
    ["แมวส้ม","Ginger", "#ffe2ad",cat("#ffa84f")+stripe("#c4652b")+e(32,43,13,9,cream)],
    ["กระต่าย","Bunny", "#ffcfdf",e(22,19,7,15,cream,2)+e(42,19,7,15,cream,2)+e(22,17,3,9,pink)+e(42,17,3,9,pink)+head(cream)],
    ["กบ","Frog", "#d6efc5",head("#84d285")+c(20,21,9,"#84d285",2)+c(44,21,9,"#84d285",2)+e(32,45,16,8,"#dcf5aa"),"frog"],
    ["หมี","Bear", "#ffe7b5",ears("#af7150")+head("#cf8b55")+e(32,43,12,8,"#ffe3b2")],
    ["เพนกวิน","Penguin", "#c3e9ff",head("#343455")+p("M15 37Q15 19 32 28Q49 19 49 37Q49 53 32 53Q15 53 15 37",cream,0),"beak"],
    ["จิ้งจอก","Fox", "#ffd6c5",cat("#f68d48")+p("M11 35Q24 35 32 44Q40 35 53 35Q52 54 32 54Q12 54 11 35",cream,0)],
    ["แพนด้า","Panda", "#d6d3ff",ears(ink)+head(cream)+e(23,35,7,8,ink)+e(41,35,7,8,ink),"panda"],
    ["น้องหมา","Puppy", "#ffdbc7",head("#ffe1a8")+e(12,28,6,13,"#995a3b",2)+e(52,28,6,13,"#995a3b",2)+e(32,44,11,8,cream)],
    ["โคอาลา","Koala", "#d6e6fb",ears("#a5abc7",10,26,13)+head("#c0c9df")+e(32,38,4,5,ink),"koala"],
    ["ลูกเจี๊ยบ","Chick", "#fff1bc",head("#ffd454")+p("M28 18Q20 10 27 10L32 15Q34 4 39 10L36 18","#ffd454"),"beak"],
    ["หมูน้อย","Piglet", "#ffdbea",ears("#fc91ab")+head("#ffb6c4")+e(32,43,9,6,"#f48ba3",2)+c(29,43,1.5)+c(35,43,1.5),"pig"],
    ["เสือ","Tiger", "#ffddac",ears("#ffb13e")+head("#ffb13e")+stripe(ink)+p("M11 33l5 2-5 2m42-4-5 2 5 2",ink)+e(32,44,13,8,cream)],
    ["ดาว","Star", "#ccc7ff",p("M32 6Q35 4 42 20L58 23Q61 25 48 38L50 55Q48 58 32 49L15 56Q11 55 16 38L4 25Q3 21 22 20Z","#ffdb59"),"wink"],
    ["ดอกไม้","Bloom", "#ffe2eb",petal(8,18,33,9,"#ff91ad")+c(32,33,17,"#ffde77",2),"smile"],
    ["ต้นอ่อน","Sprout", "#d8f6dd",leaf+head("#b6e878"),"smile"],
    ["เมฆ","Cloud", "#bedffc",p("M16 51C-1 51 2 28 15 29C14 9 44 8 46 25C61 21 67 51 47 51Z",cream),"wink"],
    ["ฟักทอง","Pumpkin", "#ffe5ce",p("M27 23L30 10 37 8 35 22","#6caa72")+e(32,36,24,18,"#ff913c",2)+e(32,36,16,18,"#ffbc51",1.5),"smile"],
    ["เห็ด","Mushroom", "#f9d2bc",e(32,40,17,15,cream,2)+p("M10 32C-3 32 10 8 32 8C54 8 67 32 54 32Z","#f76362")+c(19,23,4,cream)+c(34,16,5,cream)+c(46,25,3,cream),"low"],
    ["วาฬ","Whale", "#c5e7ff",p("M16 51Q1 47 10 37Q10 16 30 16Q47 15 49 35Q51 27 60 28Q60 39 53 42Q48 58 16 51Z","#70b7ef")+p("M24 14q-8-10-11-4m13 4q1-12 8-8"),"smile"],
    ["ปลาหมึก","Octopus", "#ffd2eb",p("M12 37Q10 13 32 13Q54 13 52 37Q64 51 49 53L41 49Q32 60 23 49L15 53Q0 51 12 37Z","#ee92bc"),"oh"],
    ["หุ่นยนต์","Robot", "#c9dcfc",p("M32 20V9")+c(32,9,4,"#ff926e",2)+p("M11 17H53V27H59V41H53V52H11V41H5V27H11Z","#97bcf1")+p("M17 25H47V46H17Z",cream),"smile"],
    ["เจ้าเขา","Horns", "#dfd4ff",p("M13 32Q4 21 12 10L24 22M51 32Q60 21 52 10L40 22","#f9da85")+head("#b695ed"),"wink"],
    ["สับปะรด","Pineapple", "#e0f4d1",p("M29 21 18 9 28 12 32 3 36 12 47 9 36 22","#55b881")+e(32,37,19,20,"#ffd568",2)+p("M23 25l4 2 3-2m5 0 3 2 4-2"),"smile"],
    ["สิงโต","Lion", "#ffe3b3",petal(9,18,33,9,"#e87d40")+c(32,34,18,"#ffcc60",2)+e(32,43,10,7,cream)]
  ];
  function portrait(i) {
    if(i===-1)return `<svg viewBox="0 0 64 64" aria-hidden="true"><circle cx="32" cy="32" r="32" fill="#5545c9"/><path d="M14 21L24 28 32 15 40 28 50 21 46 43H18Z" fill="#ffe48e"/><path d="M21 48H43" stroke="white" stroke-linecap="round" stroke-width="3"/></svg>`;
    const [,,bg,shape,kind]=faces[i]||faces[0];
    const y=kind==="low"?39:kind==="frog"?21:34;
    const eye=kind==="panda"?cream:ink;
    const eyes=e(kind==="frog"?20:24,y,2.25,3,eye)+(kind==="wink"?p("M37 35l6-2"):e(kind==="frog"?44:40,y,2.25,3,eye));
    const cheeks=e(19,y===21?36:y+5,3,1.8,pink)+e(45,y===21?36:y+5,3,1.8,pink);
    let mouth=p("M28 40Q32 45 36 40");
    if(!kind||kind==="panda")mouth=p("M29 39H35L32 42Z",ink)+p("M27 43Q30 46 32 42Q34 46 37 43");
    if(kind==="beak")mouth=p("M27 41L32 38 37 41 32 45Z","#ff921f",1.5);
    if(kind==="pig")mouth="";
    if(kind==="oh")mouth=c(32,42,3,cream,2);
    if(kind==="low")mouth=p("M29 45q3 4 6 0");
    if(kind==="koala")mouth=p("M29 45q3 3 6 0");
    return `<svg viewBox="0 0 64 64" aria-hidden="true" stroke="${ink}" stroke-linejoin="round" stroke-linecap="round">${c(32,32,32,bg)}${shape}${eyes}${cheeks}${mouth}</svg>`;
  }
  const art=[...faces.map((_,i)=>portrait(i)),portrait(-1)];
  return {names:faces.map(x=>x.slice(0,2)),art:i=>art[i===-1?24:i]||art[0]};
})();
