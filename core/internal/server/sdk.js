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
    } finally {
      clearTimeout(timeout);
    }
  }

  let sessionRequest;
  function session() {
    if (!sessionRequest) {
      sessionRequest = request("/_hostnow/api/session").catch((error) => {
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
  async function retryWrite(task) {
    for (let attempt = 0; ; attempt++) {
      try {
        return await task();
      } catch (error) {
        const transient = error instanceof TypeError || error.name === "AbortError" ||
          error.status === 503 || (error.status === 429 && error.retryAfter !== null);
        if (!transient) throw error;
        if (attempt === 4) {
          error.retry = () => enqueueWrite(task);
          throw error;
        }
        const delay = Math.min(30000, Math.max(400 * (2 ** attempt), (Number(error.retryAfter) || 0) * 1000));
        await wait(delay);
      }
    }
  }

  function enqueueWrite(task) {
    const result = queue.then(() => retryWrite(task));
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

  const store = {
    get: (collection, options) => request(storePath(collection, options)),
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
  let wanted = false;
  let reconnectDelay = 500;

  const subscribe = (handlers, callback) => {
    handlers.add(callback);
    return () => handlers.delete(callback);
  };
  function notify(handlers, ...args) {
    for (const handler of handlers) handler(...args);
  }
  function openSocket() {
    if (!wanted || socket) return;
    const url = new URL("/_hostnow/ws", location.href);
    url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
    const connection = capability
      ? new WebSocket(url, ["hostnow.gm.v1", "hostnow-gm." + capability])
      : new WebSocket(url);
    socket = connection;
    notify(statuses, { state: "connecting" });
    connection.addEventListener("open", () => {
      reconnectDelay = 500;
      notify(statuses, { state: "connected" });
    });
    connection.addEventListener("message", ({ data }) => {
      const frame = JSON.parse(data);
      if (frame.type === "presence") notify(presence, frame.count);
      if (frame.type === "error") notify(errors, frame.code);
      if (frame.type === "event") notify(events.get(frame.name) ?? [], frame.payload, { sessionId: frame.session_id });
    });
    connection.addEventListener("close", ({ code }) => {
      if (socket !== connection) return;
      socket = undefined;
      if ([1000, 1001, 4001].includes(code)) wanted = false;
      notify(statuses, { state: wanted ? "reconnecting" : "closed", code });
      if (wanted) {
        reconnectTimer = setTimeout(openSocket, reconnectDelay);
        reconnectDelay = Math.min(10000, 2 * reconnectDelay);
      }
    });
  }
  function emit(name, payload, sessionId) {
    if (socket?.readyState !== WebSocket.OPEN) return false;
    socket.send(JSON.stringify({ type: "event", name, payload, session_id: sessionId }));
    return true;
  }
  function pauseSocket() {
    clearTimeout(reconnectTimer);
    const previous = socket;
    socket = undefined;
    previous?.close();
  }
  window.addEventListener("pagehide", pauseSocket);
  window.addEventListener("pageshow", ({ persisted }) => {
    if (persisted) openSocket();
  });

  window.HostNow = Object.freeze({
    session, store: Object.freeze(store),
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
