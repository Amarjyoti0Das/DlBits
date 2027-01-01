import {
  API_PREFIX,
  ROUTES,
  CLEAR_SCOPES,
  SSE_EVENTS,
  downloadActionPath,
  store,
  getToken,
  getSavedTheme,
  applyTheme,
} from "./state.js";
import { dom, setConnState, showError, render } from "./render.js";

let sseAbort = null;
let sseReconnectTimer = null;
let sseActive = false;
let lastEventId = "";

export function authHeaders(jsonBody) {
  const h = {};
  const tok = getToken();
  if (tok) h["Authorization"] = "Bearer " + tok;
  if (jsonBody) h["Content-Type"] = "application/json";
  return h;
}

function stopSSE() {
  sseActive = false;
  if (sseReconnectTimer) { clearTimeout(sseReconnectTimer); sseReconnectTimer = null; }
  if (sseAbort) { try { sseAbort.abort(); } catch (_) {} sseAbort = null; }
}

export async function apiFetch(path, opts) {
  const res = await fetch(API_PREFIX + "/" + path, opts);
  if (res.status === 401) {
    stopSSE();
    setConnState("Auth required", false);
    showError("Bearer token required. Click Token to authenticate.");
    throw new Error("unauthorized");
  }
  if (!res.ok) {
    let msg = res.statusText || "request failed";
    try {
      const body = await res.json();
      if (body && body.error) msg = body.error;
    } catch (_) {}
    throw new Error(msg);
  }
  return res.json();
}

export async function loadSnapshot() {
  try {
    store.state = await apiFetch(ROUTES.snapshot, { headers: authHeaders(false) });
    setConnState("Connected", true);
    showError("");
    render();
  } catch (e) {
    if (e && e.message === "unauthorized") return;
    setConnState("Disconnected", false);
    showError((e && e.message) ? e.message : "connection failed");
  }
}

export async function loadThemes() {
  try {
    const themes = await apiFetch(ROUTES.themes, { headers: authHeaders(false) });
    store.themeRegistry = themes;
    const saved = getSavedTheme();
    dom.themeSelect.textContent = "";
    const list = (themes && Array.isArray(themes.order)) ? themes.order : ["auto"];
    for (const name of list) {
      const opt = document.createElement("option");
      opt.value = name;
      opt.textContent = "Theme: " + name;
      dom.themeSelect.appendChild(opt);
    }
    dom.themeSelect.value = list.includes(saved) ? saved : "auto";
    applyTheme(dom.themeSelect.value);
  } catch (_) {}
}

async function refreshIfDisconnected() {
  if (!sseActive) {
    await loadSnapshot();
  }
}

export async function runAction(id, action, body) {
  try {
    const rawPath = downloadActionPath(id, action);
    const p = rawPath.startsWith("/") ? rawPath.slice(1) : rawPath;
    await apiFetch(p, {
      method: "POST",
      headers: authHeaders(Boolean(body)),
      body: body ? JSON.stringify(body) : undefined,
    });
    await refreshIfDisconnected();
  } catch (e) {
    showError(e.message);
  }
}

export async function runRetryAll() {
  try {
    await apiFetch(ROUTES.retryAll, {
      method: "POST",
      headers: authHeaders(false),
    });
    await refreshIfDisconnected();
  } catch (e) {
    showError(e.message);
  }
}

export async function runClearAll(scope) {
  const target = (scope === CLEAR_SCOPES.completed || scope === CLEAR_SCOPES.failed) ? scope : CLEAR_SCOPES.all;
  try {
    await apiFetch(ROUTES.clear, {
      method: "POST",
      headers: authHeaders(true),
      body: JSON.stringify({ scope: target }),
    });
    await refreshIfDisconnected();
  } catch (e) {
    showError(e.message);
  }
}

export async function runUpdateYtDlp() {
  if (store.ytdlpUpdatingLocal) return;
  store.ytdlpUpdatingLocal = true;
  render();
  try {
    const res = await apiFetch(ROUTES.ytdlpUpdate, {
      method: "POST",
      headers: authHeaders(true),
      body: "{}",
    });
    if (res && res.updated) {
      store.ytdlpBannerDismissed = true;
    }
    if (res && res.message) {
      showError(res.message);
    }
    await loadSnapshot();
  } catch (e) {
    showError(e.message);
  } finally {
    store.ytdlpUpdatingLocal = false;
    render();
  }
}

export async function submitAddDownload(input, engine) {
  await apiFetch(ROUTES.downloads, {
    method: "POST",
    headers: authHeaders(true),
    body: JSON.stringify({ input: input, engine: engine }),
  });
  showError("");
  await refreshIfDisconnected();
}

let deltaTimer = null;
function scheduleDeltaRefresh() {
  if (deltaTimer) return;
  deltaTimer = setTimeout(function () {
    deltaTimer = null;
    loadSnapshot();
  }, 120);
}

function handleSSEMessage(eventName, eventId, rawData) {
  if (eventId) lastEventId = eventId;
  if (!rawData) return;
  if (eventName === SSE_EVENTS.snapshot) {
    try {
      store.state = JSON.parse(rawData);
      setConnState("Live", true);
      showError("");
      render();
    } catch (_) {}
    return;
  }
  if (eventName === SSE_EVENTS.jobLog) {
    try {
      const env = JSON.parse(rawData);
      const id = (env.payload && env.payload.id) || env.job_id || "";
      const lines = (env.payload && Array.isArray(env.payload.lines)) ? env.payload.lines : [];
      if (id && lines.length > 0) {
        if (!Array.isArray(store.globalLogs)) store.globalLogs = [];
        const stamp = new Date().toTimeString().slice(0, 8);
        for (const line of lines) {
          store.globalLogs.push(stamp + " [" + id.slice(0, 8) + "] " + line);
        }
        if (store.globalLogs.length > 2000) {
          store.globalLogs = store.globalLogs.slice(-2000);
        }
        if (store.state && Array.isArray(store.state.downloads)) {
          const dl = store.state.downloads.find(function (item) { return item.id === id; });
          if (dl) {
            dl.log_tail = (dl.log_tail || []).concat(lines).slice(-200);
          }
        }
        setConnState("Live", true);
        return;
      }
    } catch (_) {}
  }
  setConnState("Live", true);
  scheduleDeltaRefresh();
}

async function consumeSSEStream(controller) {
  const headers = authHeaders(false);
  headers["Accept"] = "text/event-stream";
  if (lastEventId) headers["Last-Event-ID"] = lastEventId;
  try {
    const res = await fetch(API_PREFIX + "/" + ROUTES.events, {
      headers: headers,
      signal: controller.signal,
    });
    if (res.status === 401) {
      stopSSE();
      setConnState("Auth required", false);
      showError("Bearer token required. Click Token to authenticate.");
      return;
    }
    if (!res.ok || !res.body) {
      throw new Error("stream unavailable");
    }
    sseActive = true;
    setConnState("Live", true);
    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buffer = "";
    let eventName = "message";
    let eventId = "";
    let dataLines = [];
    while (true) {
      const chunk = await reader.read();
      if (chunk.done) break;
      buffer += decoder.decode(chunk.value, { stream: true });
      const lines = buffer.split(/\r?\n/);
      buffer = lines.pop() || "";
      for (const line of lines) {
        if (line === "") {
          if (dataLines.length > 0) {
            handleSSEMessage(eventName, eventId, dataLines.join("\n"));
          }
          eventName = "message";
          eventId = "";
          dataLines = [];
        } else if (line.startsWith(":")) {
        } else if (line.startsWith("id:")) {
          eventId = line.slice(3).trim();
        } else if (line.startsWith("event:")) {
          eventName = line.slice(6).trim();
        } else if (line.startsWith("data:")) {
          const val = line.slice(5);
          dataLines.push(val.startsWith(" ") ? val.slice(1) : val);
        }
      }
    }
  } catch (e) {
    if (controller.signal.aborted) return;
  }
  sseActive = false;
  if (!controller.signal.aborted) {
    setConnState("Reconnecting", false);
    sseReconnectTimer = setTimeout(connectSSE, 1500);
  }
}

export function connectSSE() {
  stopSSE();
  const controller = new AbortController();
  sseAbort = controller;
  consumeSSEStream(controller);
}
