// Windows acceptance run. Only the versioned local binary, a new temporary
// profile and IPv4 loopback are allowed. No URL or data-directory arguments.
const fs = require("node:fs");
const path = require("node:path");
const os = require("node:os");
const {spawn, execFileSync} = require("node:child_process");
const {once} = require("node:events");
const {randomUUID,createHash} = require("node:crypto");
const {setTimeout: delay} = require("node:timers/promises");
const version = require("./version.json").version;
const exe = path.resolve(__dirname,"../dist",version,"hostnow-"+version+"-windows-amd64.exe");
const mode = process.argv[2];
if(!["smoke","24h","72h"].includes(mode) || process.platform!=="win32") throw Error("Use smoke, 24h or 72h on Windows");
const minutes = mode==="smoke" ? 0.25 : parseInt(mode)*60;
const interval = mode==="smoke" ? 3000 : 60000;
const output = path.resolve(process.cwd(),"soak-"+mode+".json");
const profile = fs.mkdtempSync(path.join(os.tmpdir(),"hostnow-soak-"));
const report = {version,sha256:createHash("sha256").update(fs.readFileSync(exe)).digest("hex"),
  status:"starting",minutes,intervalSeconds:interval/1000,startsAt:new Date().toISOString(),
  checks:0,submissions:0,replays:0,verificationChecks:0,maxGapSeconds:0,missedIntervals:0,samples:[]};
const save = () => {
  report.updatedAt = new Date().toISOString();
  fs.writeFileSync(output+".part",JSON.stringify(report,null,2)+"\n");
  fs.renameSync(output+".part",output);
};
const check = (value,reason) => {if(!value) throw Error(reason)};
const call = async (url,opts={})=>{
  check(new URL(url).hostname==="127.0.0.1","nonlocal request");
  return fetch(url,{redirect:"manual",signal:AbortSignal.timeout(30000),...opts});
};
const read = async (url,opts,code=200)=>{
  const r=await call(url,opts);
  check(r.status===code,"HTTP "+r.status);
  return r.json();
};
async function submit(run) {
  const join=await call(run.local_join_url);
  check(join.status===302,"join");
  const cookie=join.headers.getSetCookie().map(c=>c.split(";")[0]).join("; ");
  await join.body?.cancel();
  const base=run.local_url+"/_hostnow/api/";
  const session=await read(base+"session",{headers:{cookie}});
  const headers={cookie,"Content-Type":"application/json","X-HostNow-CSRF":session.csrf_token,"X-HostNow-Idempotency-Key":randomUUID()};
  const opts={method:"POST",headers,body:JSON.stringify({kind:"staff",table_no:"1",name:"synthetic-"+report.submissions})};
  const first=await read(base+"store/service_calls",opts,201);
  report.submissions++;
  const replay=await read(base+"store/service_calls",opts);
  check(first.record_id && first.record_id===replay.record_id && replay.replayed,"write replay");
  report.replays++;
}
function sampleProcess(id) {
  const args=["-NoProfile","-NonInteractive","-Command",
    "(Get-Process -Id "+Number(id)+") | Select-Object CPU,WorkingSet64,PrivateMemorySize64,HandleCount | ConvertTo-Json -Compress"];
  return JSON.parse(execFileSync("powershell.exe",args,{encoding:"utf8",windowsHide:true,timeout:15000}));
}
async function main(){
  let api,room,phase="launch";
  // Refuse to overwrite an existing run.
  fs.writeFileSync(output,JSON.stringify(report),{flag:"wx"});
  const child=spawn(exe,["--data-dir",profile,"ui","--port","0"],{windowsHide:true,stdio:["ignore","pipe","ignore"]});
  const exited=once(child,"exit");
  let stopped=false;
  const launched=await new Promise(resolve=>{
    let buf="";
    const timer=setTimeout(()=>resolve(null),20000);
    const end=v=>{clearTimeout(timer);resolve(v)};
    child.stdout.on("data",s=>{
      buf=(buf+s).slice(-8192);
      const match=buf.match(/Open in browser: (http:\/\/127\.0\.0\.1:\d+\/\?k=[A-Za-z0-9_-]+)/);
      if(match)end(new URL(match[1]));
    });
    child.once("exit",()=>end(null));
  });
  try {
    check(launched,"launch");
    phase="control";
    const r=await call(launched.origin+"/",{headers:{"X-HostNow-Launch-Key":launched.searchParams.get("k")}});
    const token=(await r.text()).match(/window\.__HOSTNOW_TOKEN__ = "([^"]+)"/)?.[1];
    check(token,"control");
    api=(p,method="GET",json)=>read(launched.origin+"/api/admin/"+p,{method,
      headers:{"X-HostNow-System-Token":token,"Content-Type":"application/json"},body:JSON.stringify(json)});
    const backup="backup/smart-cafe";
    await api(backup,"PUT",{minutes:15,keep:3});
    room=await api("start","POST",{site_id:"smart-cafe",mode:"lan",lan_ip:"127.0.0.1"});
    check(room.local_only && !room.auto_lan && room.run_id,"local host");
    const start=Date.now(), end=start+minutes*60000;
    Object.assign(report,{status:"running",hostingAt:new Date(start).toISOString(),plannedEnd:new Date(end).toISOString()});
    let last=start, lastSample=0, lastWrite=0;
    for(;;){
      const now=Date.now();
      const gap=(now-last)/1000;
      if(gap>interval/1000*1.5) report.missedIntervals+=Math.max(1,Math.round(gap*1000/interval)-1);
      report.maxGapSeconds=Math.max(report.maxGapSeconds,gap);
      last=now;
      phase="state";
      const s=await api("state?view=summary");
      check(s.host_status==="online" && s.active?.run_id===room.run_id && s.active.local_only,"round changed");
      check(!s.backups["smart-cafe"].failed,"backup");
      report.checks++;
      if(now-lastWrite>=299000 || mode==="smoke"){
        phase="submit and replay";
        await submit(room);
        lastWrite=now;
      }
      if(now-lastSample>=1799000 || mode==="smoke"){
        phase="metrics and verification";
        const d=await api("diagnostics");
        const h=await api(backup);
        if(lastSample && mode!=="smoke"){
          check(h.points.length>0 && h.points.length<=3 && now-Date.parse(h.points[0].created)<20*60000,"late timer");
          await api(backup+"/"+h.points[0].id+"/verify","POST");
          report.verificationChecks++;
        }
        report.samples.push({elapsedSeconds:Math.round((now-start)/1000),heap:d.go_heap_bytes,goroutines:d.goroutines,
          copies:h.points.length,...sampleProcess(child.pid)});
        lastSample=now;
      }
      save();
      if(now>=end)break;
      await delay(Math.max(0,Math.min(end,now+interval)-Date.now()));
    }
    phase="stop";
    await api("stop","POST",{run_id:room.run_id});
    stopped=true;
    phase="final trial restore";
    const h=await api(backup);
    check(!h.failed && h.points.length,"stop backup");
    report.restoredRecords=(await api(backup+"/"+h.points[0].id+"/verify","POST")).records;
    report.verificationChecks++;
    // Smart Cafe seeds one store_config record before accepting service calls.
    check(report.restoredRecords===report.submissions+1 && report.replays===report.submissions,"incorrect restored count");
    check((await api("state")).host_status==="offline","not stopped");
    report.status=report.missedIntervals?"completed_with_gaps":"passed";
  } catch {
    report.status="failed";report.failedAt=phase;
    process.exitCode=1;
  } finally {
    if(room && !stopped) await api("stop","POST",{run_id:room.run_id}).catch(()=>{});
    if(child.exitCode===null && !child.signalCode) child.kill();
    await exited;
    // Only remove this test's mkdtemp directory after its child exits.
    if(path.dirname(profile)===path.resolve(os.tmpdir()) && /^hostnow-soak-[A-Za-z0-9_-]+$/.test(path.basename(profile))){
      try{fs.rmSync(profile,{recursive:true,force:true,maxRetries:3})}catch{report.cleanupNeeded=true}
    }
    save();
    console.log(report.status,report.checks,report.submissions,report.failedAt||"");
  }
}
main().catch(()=>{console.error("Could not start isolated run. Check the output path and binary.");process.exitCode=1});
