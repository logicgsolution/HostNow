"use strict";
let english=new URLSearchParams(location.search).get("lang")==="en";
try{if(!location.search.includes("lang="))english=localStorage.getItem("moon.lang")==="en"}catch{}
const t=(th,en)=>english?en:th;
const teams=()=>({town:t("ชาวบ้าน","Village"),pack:t("ฝูงหมาป่า","Pack"),solo:t("อิสระ","Independent")});
const winners=()=>({town:t("หมู่บ้านปลอดภัย","The village is safe"),pack:t("ฝูงหมาป่าชนะ","The pack wins"),killer:t("ฆาตกรชนะ","The loner wins"),jester:t("ตัวตลกชนะ","The jester wins"),draw:t("เสมอกัน","A draw")});
const roles=()=>{
 const role=(side,th,en,what,how)=>({team:side,name:t(th,en),text:t(what,how)});
 return {
  wolf:role("pack","หมาป่า","Wolf","เลือกเหยื่อคืนละหนึ่งคน ฝูงโจมตีคนที่ได้เสียงสูงสุด ถ้าเสมอหรือเลือกโดนหมาป่า จะไม่มีเหยื่อ ไม่แสดงชื่อคนในฝูง","Vote for a victim at night. A tie or a wolf topping the vote spares everyone. Pack identities stay hidden."),
  villager:role("town","ชาวบ้าน","Villager","ฟังคำให้การ หาเบาะแส และโหวตตอนกลางวัน กลางคืนกดพร้อมเพื่อปกปิดบทบาท","Listen for inconsistencies and vote by day. Tap ready at night to conceal your role."),
  seer:role("town","ผู้หยั่งรู้","Seer","เลือกผู้เล่นอื่นสองคนในคืนเดียวกัน เช้าเปิดไพ่ดูว่าคู่นี้มีร่องรอยหมาป่าหรือจ่าฝูงหรือไม่ ระบบไม่ระบุคน สมุนไม่ทิ้งร่องรอย","Check two other players together. At dawn, peek for a single clue about the pair. A wolf or alpha leaves a trace. A minion does not. No names are disclosed."),
  doctor:role("town","หมอ","Doctor","ปกป้องหนึ่งคนจากการโจมตีตอนกลางคืน เลือกตัวเองหรือคนเดิมซ้ำได้","Protect one person against night attacks. You may protect yourself or repeat a target."),
  guard:role("town","ผู้พิทักษ์","Guardian","ปกป้องหนึ่งคนรวมถึงตัวเองจากการโจมตีตอนกลางคืน ห้ามเลือกคนเดิมสองคืนติดกัน","Shield one person from night attacks, including yourself. Never choose the same person two nights in a row."),
  hunter:role("town","นายพราน","Hunter","เมื่อออกจากเกม มีเวลา 30 วินาทีเลือกผู้เล่นที่ยังอยู่ให้ออกตามหนึ่งคน หรือเลือกผ่าน","When eliminated, you have 30 seconds to take one living player with you or pass."),
  witch:role("town","แม่มด","Witch","เลือกใช้ยาได้คืนละหนึ่งอย่าง ยาช่วยเหยื่อของฝูงโดยไม่ต้องรู้ชื่อ หรือยาพิษโจมตีผู้เล่นอื่น มีอย่างละขวดตลอดเกม ถ้าไม่มีเหยื่อจะไม่เสียยาช่วย","Use at most one potion each night. Rescue the pack’s victim without knowing their name, or poison another player. One dose each per game. No victim means no rescue dose spent."),
  cupid:role("town","กามเทพ","Matchmaker","คืนแรกเลือกสองคนให้เป็นคู่กัน ถ้าคนหนึ่งออก อีกคนออกด้วย ทั้งสองยังชนะตามฝ่ายเดิม","Link two players on the first night. If one falls, the other follows. Both keep their original victory conditions."),
  alpha:role("pack","จ่าฝูง","Alpha","เลือกเหยื่อเหมือนหมาป่า หรือเปลี่ยนเหยื่อเป็นหมาป่าได้สำเร็จหนึ่งครั้ง ถ้าเสียงฝูงตรงกันและเหยื่อไม่ถูกป้องกัน","Hunt as a wolf or try to convert the pack’s chosen victim instead. One successful conversion per game. Protection prevents it."),
  minion:role("pack","สมุนหมาป่า","Minion","เปิดไพ่ดูจำนวนหมาป่าและจ่าฝูงที่ยังอยู่ ไม่เห็นชื่อ ช่วยฝูงโดยโหวตตอนกลางวัน ไม่มีพลังโจมตีกลางคืน","Peek at your card to see how many wolves and alphas are alive. Names stay hidden. Influence the daytime vote. You have no night attack."),
  jester:role("solo","ตัวตลก","Jester","ชนะทันทีถ้าถูกโหวตออกตอนกลางวัน ออกด้วยวิธีอื่นจะไม่ชนะ","Win immediately by getting voted out in daylight. Other eliminations do not count."),
  killer:role("solo","ฆาตกร","Loner","เลือกโจมตีผู้เล่นอื่นคืนละหนึ่งคน ชนะเมื่อเหลือรอดเพียงคนเดียว","Strike another player at night. Win as the sole survivor.")
 };
};
const moves=()=>({hunt:t("ล่า","Hunt"),turn:t("เปลี่ยนเป็นหมาป่า","Convert"),strike:t("โจมตี","Strike"),protect:t("ปกป้อง","Protect"),link:t("จับคู่","Link"),heal:t("ช่วยเหยื่อของฝูง","Save the pack’s victim"),poison:t("ใช้ยาพิษ","Poison"),shoot:t("เลือกคนออกตาม","Last shot"),vote:t("ลงคะแนน","Vote"),see:t("ตรวจคู่","Check pair"),skip:t("ผ่าน","Pass")});
const phases=()=>({draw:t("เลือกไพ่","Draw a card"),classic:t("ผู้ดำเนินเกมคุมรอบ","Narrated game"),night:t("กลางคืน","Night"),discuss:t("วงสนทนา","Discussion"),vote:t("ลงคะแนน","Ballot"),resolve:t("รอสรุปผล","Resolving"),shot:t("นายพรานตัดสินใจ","Hunter’s last shot"),over:t("จบรอบ","Round complete")});
const advice=side=>({
 town:t("ฝ่ายชาวบ้านชนะเมื่อหมาป่า จ่าฝูง และฆาตกรออกหมด","The village wins when all wolves, the alpha and the loner are gone."),
 pack:t("ฝูงชนะเมื่อรวมสมุนแล้วมีอย่างน้อยครึ่งหนึ่งของผู้รอด ต้องมีหมาป่าหรือจ่าฝูงอยู่และไม่มีฆาตกร","The pack including its minion wins at parity with a wolf or alpha alive and the loner gone."),
 solo:t("มีเงื่อนไขชนะเฉพาะตัว","You have an individual victory condition.")
})[side];
function count(d){return Object.values(d).reduce((a,b)=>a+b,0)}
function suggested(n){
 const size=Math.min(24,Math.max(4,n||6));
 const d={wolf:Math.max(1,Math.floor((size+1)/4)),seer:1};
 if(size>=5)d.doctor=1;
 if(size>=8)d.hunter=1;
 if(size>=12)d.witch=1;
 d.villager=size-count(d);
 return d;
}
