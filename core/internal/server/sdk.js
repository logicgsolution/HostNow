(() => {
  "use strict";

  const capabilityKey = "hostnow.gm.capability";
  const fragment = /^#hostnow-gm=([A-Za-z0-9_-]{43})$/.exec(location.hash);
  let capability = fragment?.[1] ?? "";
  try {
    if (fragment) sessionStorage.setItem(capabilityKey, capability);
    else capability = sessionStorage.getItem(capabilityKey) ?? "";
  } catch {
    // A fresh GM launch works even when browser storage is disabled.
  }
  if (fragment) history.replaceState(null, "", location.pathname + location.search);

  const authorityHeaders = () => capability ? { "X-HostNow-GM-Capability": capability } : {};
  const wait = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

  async function request(path, options = {}) {
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 8000);
    try {
      const response = await fetch(path, {
        ...options, cache: "no-store", credentials: "same-origin", redirect: "error", signal: controller.signal,
        headers: { ...authorityHeaders(), ...options.headers },
      });
      if (!response.ok) {
        const body = await response.json().catch(() => ({}));
        const error = new Error(body.error || "HostNow request failed");
        error.status = response.status;
        error.retryAfter = response.headers.get("Retry-After");
        throw error;
      }
      return await response.json();
    } catch (error) {
      if (path !== "/_hostnow/api/session" && (!error.status || error.status >= 500 || error.status === 403)) scheduleCheck();
      throw error;
    } finally {
      clearTimeout(timeout);
    }
  }

  let sessionRequest;
  function session() {
    if (!sessionRequest) {
      sessionRequest = request("/_hostnow/api/session").catch((error) => {
        scheduleCheck();
        sessionRequest = undefined;
        throw error;
      });
    }
    return sessionRequest;
  }

  function storePath(collection, options = {}) {
    let path = "/_hostnow/api/store/" + encodeURIComponent(collection);
    if (options.recordId) path += "/" + encodeURIComponent(options.recordId);
    const query = new URLSearchParams();
    if (options.limit !== undefined) query.set("limit", options.limit);
    if (options.since) query.set("since", options.since);
    if (options.cursor) query.set("cursor", options.cursor);
    if (options.sessionId) query.set("session_id", options.sessionId);
    const params = query.toString();
    return params ? path + "?" + params : path;
  }

  function newKey() {
    const bytes = crypto.getRandomValues(new Uint8Array(16));
    bytes[6] = (bytes[6] & 15) | 64;
    bytes[8] = (bytes[8] & 63) | 128;
    const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("");
    return [hex.slice(0, 8), hex.slice(8, 12), hex.slice(12, 16), hex.slice(16, 20), hex.slice(20)].join("-");
  }

  let queue = Promise.resolve();
  async function retryRequest(task, allowManualRetry = false) {
    for (let attempt = 0; ; attempt++) {
      try {
        return await task();
      } catch (error) {
        const transient = error instanceof TypeError || error.name === "AbortError" ||
          error.status === 503 || (error.status === 429 && error.retryAfter !== null);
        if (!transient) throw error;
        if (attempt === 4) {
          if (allowManualRetry) error.retry = () => enqueueWrite(task);
          throw error;
        }
        const delay = Math.min(30000, Math.max(400 * (2 ** attempt), (Number(error.retryAfter) || 0) * 1000));
        await wait(delay);
      }
    }
  }

  function enqueueWrite(task) {
    const result = queue.then(() => retryRequest(task, true));
    queue = result.catch(() => {});
    return result;
  }

  function write(method, collection, data, options) {
    const path = storePath(collection, options);
    const key = options.idempotencyKey ?? newKey();
    const body = method === "DELETE" ? undefined : JSON.stringify(data);
    let actor;
    return enqueueWrite(async () => {
      actor ??= await session();
      const headers = { "X-HostNow-Idempotency-Key": key };
      if (actor.csrf_token) headers["X-HostNow-CSRF"] = actor.csrf_token;
      if (body !== undefined) headers["Content-Type"] = "application/json";
      return request(path, { method, headers, body });
    });
  }

  // Iterate the keyset cursor, including the final partial page. Transient
  // rate limits apply across tabs behind a shared network address.
  async function all(collection, options = {}) {
    let cursor = options.cursor || 0;
    const records = [];
    do {
      const path = storePath(collection, { ...options, limit: 50, cursor });
      const page = await retryRequest(() => request(path));
      if (!Array.isArray(page.records) || (page.next_cursor && page.next_cursor <= cursor)) {
        throw new Error("Invalid HostNow page");
      }
      records.push(...page.records);
      cursor = page.next_cursor;
    } while (cursor);
    return records;
  }

  const store = {
    all,
    get: (collection, options) => options?.retryTransient ? retryRequest(() => request(storePath(collection, options))) : request(storePath(collection, options)),
    submit: (collection, data, options = {}) => write("POST", collection, data, options),
    set: (collection, data, options = {}) => write(options.recordId ? "PUT" : "POST", collection, data, options),
    remove: (collection, recordId, options = {}) => write("DELETE", collection, undefined, { ...options, recordId }),
  };

  const events = new Map();
  const presence = new Set();
  const errors = new Set();
  const statuses = new Set();
  let socket;
  let reconnectTimer;
  let connectDeadline;
  let pagePaused = false;
  let wanted = false;
  let reconnectDelay = 500;
  let checkTimer, checking=false, notice, lost=false, suspendedAt=0, failures=0;
  // Only probe the current guest origin after a problem. A room token,
  // host capability or pending write must never travel to a replacement URL.
  function scheduleCheck(delay=1300) {
    if(capability || pagePaused || checking || checkTimer) return;
    checkTimer=setTimeout(checkGuest, delay+Math.random()*350);
  }
  function clearNotice(){
    failures=0;
    clearTimeout(checkTimer);checkTimer=undefined;
    notice?.remove();notice=undefined;
  }
  function showNotice(expired){
    if (!document.body) return;
    const th=(document.documentElement.lang||navigator.language).startsWith("th");
    const message=expired ? (th?"กรุณาสแกน QR ล่าสุดเพื่อเข้าร่วมอีกครั้ง":"Scan the latest QR to rejoin.")
      : (th?"กำลังเชื่อมใหม่ หากลิงก์เปลี่ยนให้สแกน QR ล่าสุด":"Reconnecting. If the link changed, scan the latest QR.");
    if(!notice){
      notice=document.createElement("button");
      notice.type="button";notice.id="hostnow-retry";notice.setAttribute("aria-live","polite");
      notice.style.cssText="position:fixed;z-index:2147483646;top:max(8px,env(safe-area-inset-top));left:50%;transform:translateX(-50%);width:min(94%,440px);border:1px solid #f9c678;padding:11px 16px;color:#fff3d8;background:#422c0e;border-radius:14px;font:500 15px/1.5 system-ui;cursor:pointer";
      notice.onclick=()=>{clearTimeout(checkTimer);checkTimer=undefined;checkGuest()};
      document.body.append(notice);
    }
    notice.textContent=message+(th?" · ลองอีกครั้ง":" · Retry");
  }
  async function checkGuest(){
    checkTimer=undefined;
    if(checking||capability||pagePaused)return;
    checking=true;
    try{
      const current=await request("/_hostnow/api/session");
      if (pagePaused) return;
      const previous=sessionRequest?await sessionRequest.catch(()=>null):null;
      if(!current.session_id || (previous && (previous.run_id!==current.run_id || previous.session_id!==current.session_id))){
        showNotice(true);
        return;
      }
      sessionRequest=Promise.resolve(current);
      if(lost && wanted){pauseSocket();reconnectDelay=500}
      lost=false;clearNotice();openSocket();
    }catch(err){
      if(pagePaused)return;
      const expired=err.status===401||err.status===403;
      showNotice(expired);failures++;
      if(!expired && failures<8) {
        checkTimer=setTimeout(checkGuest,Math.min(30000,1200*2**failures)+Math.random()*600);
      }
    }finally{checking=false}
  }

  const subscribe = (handlers, callback) => {
    handlers.add(callback);
    return () => handlers.delete(callback);
  };
  function notify(handlers, ...args) {
    for (const handler of handlers) handler(...args);
  }
  function openSocket() {
    if (!wanted || socket || pagePaused) return;
    clearTimeout(reconnectTimer);
    const url = new URL("/_hostnow/ws", location.href);
    url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
    const connection = capability
      ? new WebSocket(url, ["hostnow.gm.v1", "hostnow-gm." + capability])
      : new WebSocket(url);
    socket = connection;
    // A stalled handshake can otherwise block reconnect after changing Wi-Fi.
    connectDeadline = setTimeout(() => {
      if (socket === connection && connection.readyState === WebSocket.CONNECTING) connection.close();
    }, 12000);
    connection.addEventListener("open", () => {
      if (socket !== connection) return;
      clearTimeout(connectDeadline);
      reconnectDelay = 500;
      lost=false; clearNotice();
      notify(statuses, { state: "connected" });
    });
    connection.addEventListener("message", ({ data }) => {
      if (socket !== connection) return;
      const frame = JSON.parse(data);
      if (frame.type === "presence") notify(presence, frame.count);
      if (frame.type === "error") notify(errors, frame.code);
      if (frame.type === "event") notify(events.get(frame.name) ?? [], frame.payload, { sessionId: frame.session_id });
    });
    connection.addEventListener("close", ({ code }) => {
      if (socket !== connection) return;
      clearTimeout(connectDeadline);
      socket = undefined;
      if ([1000, 1001, 4001].includes(code)) wanted = false;
      if (wanted) {
        scheduleCheck(2500);
        // Spread a roomful of retries instead of reconnecting every guest at once.
        reconnectTimer = setTimeout(openSocket, reconnectDelay * (0.75 + Math.random() / 4));
        reconnectDelay = Math.min(10000, 2 * reconnectDelay);
      }
      notify(statuses, { state: wanted ? "reconnecting" : "closed", code });
    });
    notify(statuses, { state: "connecting" });
  }
  function emit(name, payload, sessionId) {
    if (socket?.readyState !== WebSocket.OPEN) return false;
    socket.send(JSON.stringify({ type: "event", name, payload, session_id: sessionId }));
    return true;
  }
  function pauseSocket() {
    clearTimeout(reconnectTimer);
    clearTimeout(connectDeadline);
    const previous = socket;
    socket = undefined;
    previous?.close();
  }
  window.addEventListener("pagehide", () => {
    pagePaused = true;
    clearTimeout(checkTimer);checkTimer=undefined;
    pauseSocket();
  });
  window.addEventListener("pageshow", () => {
    pagePaused = false;
    openSocket();
  });
  window.addEventListener("offline",()=>{lost=true;scheduleCheck(300)});
  function resumeNetwork(){
    if(pagePaused)return;
    if(capability){if(lost){pauseSocket();lost=false}openSocket();return}
    if(lost||notice){clearTimeout(checkTimer);checkTimer=undefined;scheduleCheck(50)}
    else openSocket();
  }
  window.addEventListener("online", resumeNetwork);
  window.addEventListener("pageshow",resumeNetwork);
  document.addEventListener("visibilitychange",()=>{
    if(document.hidden){suspendedAt=Date.now();return}
    if(suspendedAt && Date.now()-suspendedAt>30000 && wanted) lost=true;
    suspendedAt=0;resumeNetwork();
  });

  window.HostNow = Object.freeze({
    session, newKey, store: Object.freeze(store),
    rt: Object.freeze({
      connect() {
        wanted = true;
        clearTimeout(reconnectTimer);
        openSocket();
      },
      disconnect() {
        wanted = false;
        pauseSocket();
      },
      emit: (name, payload) => emit(name, payload),
      sendTo: (sessionId, name, payload) => emit(name, payload, sessionId),
      on(name, callback) {
        if (!events.has(name)) events.set(name, new Set());
        return subscribe(events.get(name), callback);
      },
      onPresence: (callback) => subscribe(presence, callback),
      onStatus: (callback) => subscribe(statuses, callback),
      onError: (callback) => subscribe(errors, callback),
    }),
  });
})();
