"use strict";
// Original cut-paper scenery and role seals. No external images or fonts.
const svg=(v,s,cls="")=>`<svg class="${cls}" viewBox="${v}" aria-hidden="true" xmlns="http://www.w3.org/2000/svg">${s}</svg>`;
const crescent=`<path fill="#ffe2a2" d="M31 4A28 28 0 1 0 60 37 24 24 0 0 1 31 4"/><path fill="#fff1cd" d="M47 4l2.8 10.2L60 17l-10.2 2.8L47 30l-2.8-10.2L34 17l10.2-2.8Z"/>`;
const emblem=()=>svg("0 0 64 64",crescent,"emblem");
const marks={
 eye:"M2 12Q12 -3 22 12Q12 27 2 12ZM16 12a4 4 0 1 1-8 0 4 4 0 1 1 8 0",
 book:"M2 5q5-2 10 1 5-3 10-1v15q-5-2-10 0-5-2-10 0Zm10 1v14",
 x:"m6 6 12 12M18 6 6 18",plus:"M4 12h16M12 4v16",minus:"M4 12h16",
 people:"M15 21v-2a6 5 0 0 0-12 0v2M13 7a4 4 0 1 1-8 0 4 4 0 0 1 8 0M16 4a4 4 0 0 1 0 7m1 4q5 1 4 6",
 arrow:"M4 12h16m-7-7 7 7-7 7",check:"m4 12 5 5L20 6",save:"M6 3h12v18l-6-4-6 4Z",
 cards:"M9 3h12v17H9zM5 5 2 18l5 2m5-9 3-4 3 4-3 4Z",
 lock:"M5 10h14v11H5zM8 10V7a4 4 0 0 1 8 0v3m-4 4v3",
 clock:"M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 6v6l3 2",
 redo:"M4 12a8 8 0 1 1 2 6M3 5v7h7",back:"M20 12H4m7-7-7 7 7 7"
};
const icon=name=>svg("0 0 24 24",`<path d="${marks[name]}" stroke="currentColor" fill="none" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>`,"icon");
function scene(){
 const tree=(x,y,k)=>`<path transform="translate(${x} ${y}) scale(${k})" d="M-2 0v-9h-13l8-15h-5l8-14h-5l9-23 9 23H4l8 14H7l8 15H2V0Z"/>`;
 const trees=(n,y,k)=>Array.from({length:n},(_,i)=>tree(i*720/n,y+14*Math.sin(i/4),k+(i%5)*.11)).join("");
 const house=(x,y,k,c)=>`<g transform="translate(${x} ${y}) scale(${k})"><path fill="#172137" d="M-26 0v-30l18-26h25l19 26V0Z"/><path d="M-26 0v-31l18-24 18 24V0" fill="${c}"/><path fill="#151f33" d="M-33-28-9-61h27l24 33H9L-9-52-26-28Z"/><path d="M-33-28-9-61h27" stroke="#b9b1a2" stroke-width="2" fill="none"/><path fill="#ffcd76" d="M-12-36h6v7h-6zm-7 15h6v8h-6zm13 0h6v8h-6zm21 3h5v6h-5zm10 0h5v6h-5z"/></g>`;
 const stars=Array.from({length:46},(_,i)=>`<circle cx="${i*107%715}" cy="${(i*71)%123}" r="${.5+i%3*.36}" fill="#ffecc1"/>`).join("");
 return svg("0 0 720 260",`<defs>
 <linearGradient id="sky" x2="0" y2="1"><stop stop-color="#172741"/><stop offset=".55" stop-color="#426384"/><stop offset="1" stop-color="#d99888"/></linearGradient>
 <radialGradient id="mist"><stop stop-color="#ffce8a" stop-opacity=".64"/><stop offset="1" stop-color="#ffce8a" stop-opacity="0"/></radialGradient></defs>
 <path fill="url(#sky)" d="M0 0h720v260H0z"/>${stars}
 <circle cx="494" cy="87" r="116" fill="url(#mist)"/><circle cx="494" cy="87" r="56" fill="#ffe5af"/><path fill="#fad49b" d="M475 46a16 11 0 0 1 28-7l-4 14h-24zM523 65q30 27-13 54l10-29-11-10z"/>
 <g fill="#bdc6cf" opacity=".42"><path d="m243 89 144-13 21 6 59 3-198 6zm235 21 122-11 104 8zM5 51l117-11 83 9Z"/></g>
 <path fill="#344e6c" d="m0 72 88 55 72-23 67 38 73-40 62 49 54-28 18 3 62-32 60 52 62-34 41 8 61-67v207H0Z"/>
 <path fill="#56718a" d="m396 134 100-40-21 20-7-5-18 22-10-2-26 13z"/>
 <g fill="#233f56">${trees(52,203,.53)}</g>
 <path d="M0 160q180-89 352 20t368-46v126H0" fill="#132d40"/>
 <g fill="#17374a">${trees(32,239,.97)}</g>
 <path d="M290 212q186-62 430-17v65H200" fill="#264659"/>
 ${house(383,203,.64,"#744850")}${house(441,207,.86,"#875659")}
 <path fill="#1b293f" d="M509 197V127l13-46 15 46v70z"/><path d="M506 134l16-55 18 55Z" fill="#101d31"/><path fill="#ffd188" d="M518 141h7v12h-7z"/>
 ${house(483,211,1.06,"#68414d")}${house(555,209,.88,"#915758")}${house(620,222,.66,"#664854")}
 <path fill="#111f31" d="M0 178q194 0 366 36t354-41v87H0Z"/>
 <g fill="#0d192a">${tree(326,257,2.1)}${tree(356,264,1.58)}${tree(685,275,3.7)}${tree(639,253,2.3)}${tree(613,270,1.65)}${tree(38,262,3.54)}${tree(125,256,2.3)}</g>
 <path d="M428 84q9-3 15 3 1-7 10-9m-78 14q9-2 11 4 3-6 8-6m10-30q8-1 11 5 3-5 10-5" stroke="#172439" stroke-width="3" fill="none"/>`,"scene");
}
const wolfShape=`<path fill="#192339" d="m13 13 26 18h20l26-18-5 34 8 16-16 1-23 26-24-26-16-1 10-17z"/><path fill="#677890" d="M13 13l25 23-10 6 10 26-19-21Zm72 0L60 36l10 6-10 26 19-21Z"/><path fill="#e1d4c4" d="m25 63 12-2 12-20 12 20 12 2-24 27z"/><path fill="#fed480" d="m24 48 16 6-4 5-9-3zm50 0-16 6 4 5 9-3z"/><path fill="#192339" d="M41 70h16l-8 9z"/>`;
const seals={
 wolf:wolfShape,
 alpha:wolfShape+`<path fill="#ffd16d" stroke="#7e4624" stroke-width="2" d="M29 10l11 9 9-15 9 15 11-9-6 21H35Z"/>`,
 villager:`<path fill="#453448" d="M20 81V45l30-29 30 29v36z"/><path fill="#af6350" d="M26 80V47l24-23 24 23v33"/><path d="M10 53 50 12l40 41-10 4-30-31-30 31Z" fill="#263349"/><path fill="#ffe5a3" d="M44 80V60a6 6 0 1 1 12 0v20zM31 51h8v11h-8zm30 0h8v11h-8zM45 36h10v10H45z"/>`,
 seer:`<circle cx="50" cy="45" r="34" fill="#66579e" stroke="#ffe6b3" stroke-width="3"/><path fill="#c5b1ef" d="M25 30q28-29 47 3L48 21Z"/><path fill="#fff3d2" d="M21 47Q50 18 79 47 50 74 21 47Z"/><circle cx="50" cy="47" r="12" fill="#1f2b49"/><path fill="#f5db90" d="m50 38 3 6 6 3-6 2-3 7-3-7-6-2 6-3ZM30 72h40l8 14H22z"/>`,
 doctor:`<path fill="#f4dfb5" d="M37 25v-8h26v8h7V11H30v14z"/><rect x="13" y="26" width="74" height="55" rx="9" fill="#265b52" stroke="#dcb97c" stroke-width="3"/><path fill="#f2e6ba" d="M44 35h12v13h13v12H56v13H44V60H31V48h13z"/>`,
 guard:`<path d="M50 10q16 11 35 12-2 50-35 68Q17 72 15 22q19-1 35-12" fill="#244865" stroke="#ffdfa6" stroke-width="4"/><path fill="#47779a" d="M50 18l26 10Q74 66 50 80Z"/><path fill="#ffe4a6" d="m50 23 6 20 18 5-18 5-6 17-6-17-18-5 18-5z"/>`,
 hunter:`<path d="M18 16Q108 50 18 84L48 50Z" fill="none" stroke="#ffe4ab" stroke-width="5"/><path stroke="#523442" stroke-width="4" d="M18 50h63"/><path fill="#523442" d="M91 50 70 38v24zM33 50 18 39H6l12 11L6 61h12Z"/>`,
 witch:`<path d="m20 63 23-47 34-5-19 15 22 37z" fill="#31274b"/><path d="M25 51h50l6 11H19Z" fill="#dc8777"/><ellipse cx="50" cy="68" rx="44" ry="10" fill="#211d37"/><path fill="#ffde94" d="m44 49 13 1 1 13H44Z"/>`,
 cupid:`<path fill="#c05d70" stroke="#ffe7b2" stroke-width="3" d="M50 81 16 47Q2 13 34 17l16 14 16-14q32-4 18 30z"/><path stroke="#ffe5b1" stroke-width="5" d="M11 78 84 22m-3 15 5-18-19 1M9 66l2 12 13 1"/>`,
 minion:`<path fill="#28293f" d="M8 30 50 43l42-13-10 30-19 9-13-11-13 11-19-9Z"/><path fill="#ffd485" d="M20 44l21 8-8 5-9-3zm60 0-21 8 8 5 9-3Z"/><path d="m43 65 7 14 8-14" fill="#ffe4b8"/>`,
 jester:`<path fill="#993e4f" d="M24 74 11 23q17-5 28 17L52 9l12 31q11-22 25-17L76 74Z"/><path fill="#f2b966" d="M39 40 52 9l12 31-13 30zM22 69h56v11H22z"/><g fill="#fff1c6"><circle cx="11" cy="23" r="6"/><circle cx="52" cy="10" r="6"/><circle cx="89" cy="23" r="6"/></g>`,
 killer:`<path fill="#21293c" d="m10 78 22-55 18-12 19 12 21 55-40 12z"/><path fill="#0c1626" d="m26 66 9-29 15-12 15 12 9 29-24 10z"/><path fill="#f99680" d="m32 46 15 7-9 2zm36 0-15 7 9 2Z"/>`
};
function seal(r){
 const side=roles()[r]?.team;
 const tone=side==="pack"?"#b85d53":side==="solo"?"#9272b9":"#548b90";
 return svg("0 0 100 100",`<circle cx="50" cy="50" r="48" fill="${tone}"/><circle cx="50" cy="50" r="43" stroke="#ffe7b0" opacity=".48" fill="none"/><path d="M11 32h78M6 50h88M12 70h76" stroke="#ffefd1" opacity=".16"/>${seals[r]}`,"seal");
}
function avatar(i){
 const colors=["#ffc578","#8ad3c1","#c4b2ee","#f49b8b","#a8cef4","#f7c8cf"];
 const n=i%4;
 const ears=["M13 32 10 8l24 13 20-13-3 24","M12 32Q0 0 24 16l8 8 8-8Q64 0 52 32","M16 33Q4-18 29 16l3 7 3-7q25-34 13 17","M13 31Q5 7 32 15q27-8 19 16"];
 return svg("0 0 64 64",`<circle cx="32" cy="32" r="32" fill="${colors[i%6]}"/><g fill="#213148"><path d="${ears[n]}"/><ellipse cx="32" cy="36" rx="22" ry="19"/></g><g fill="#fff4d3"><circle cx="23" cy="33" r="4"/><circle cx="41" cy="33" r="4"/><path d="m28 40 4 4 4-4Z"/></g><path d="m30 15 4 8 5-6" stroke="${colors[i%6]}" stroke-width="3" fill="none"/>`,"avatar");
}
