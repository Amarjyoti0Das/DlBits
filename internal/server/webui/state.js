import {
  API_PREFIX,
  ROUTES,
  ACTIONS,
  CLEAR_SCOPES,
  SSE_EVENTS,
  downloadActionPath,
} from "./protocol_gen.js";

export {
  API_PREFIX,
  ROUTES,
  ACTIONS,
  CLEAR_SCOPES,
  SSE_EVENTS,
  downloadActionPath,
};
const TOKEN_KEY = "dlbits_bearer_token";
const THEME_KEY = "dlbits_web_theme";

export const TAB_LABELS = {
  all: "All Tasks",
  active: "Running",
  pending: "Pending",
  completed: "Completed",
  failed: "Failed",
};

export function availableActions(status) {
  if (status === "active" || status === "queued" || status === "probing") {
    return { primary: ACTIONS.pause, primaryLabel: "Pause", canCancel: true };
  }
  if (status === "paused") {
    return { primary: ACTIONS.resume, primaryLabel: "Resume", canCancel: true };
  }
  if (status === "failed" || status === "canceled") {
    return { primary: ACTIONS.retry, primaryLabel: "Retry", canCancel: false };
  }
  return { primary: "", primaryLabel: "", canCancel: false };
}

export const store = {
  state: { downloads: [], stats: {}, health: {}, config: {} },
  themeRegistry: null,
  activeTab: "all",
  searchQuery: "",
  sortField: "created",
  sortDesc: true,
  selectedId: "",
  inspectorTab: "overview",
  sidebarOpen: true,
  inspectorOpen: true,
  paletteIndex: 0,
  filteredPalette: [],
  ytdlpBannerDismissed: false,
  ytdlpUpdatingLocal: false,
};

export function getToken() {
  try { return sessionStorage.getItem(TOKEN_KEY) || ""; } catch (_) { return ""; }
}

export function setToken(v) {
  try {
    if (v) sessionStorage.setItem(TOKEN_KEY, v);
    else sessionStorage.removeItem(TOKEN_KEY);
  } catch (_) {}
}

export function getSavedTheme() {
  try { return localStorage.getItem(THEME_KEY) || "auto"; } catch (_) { return "auto"; }
}

export function setSavedTheme(v) {
  try { localStorage.setItem(THEME_KEY, v); } catch (_) {}
}

export function fmtBytes(n) {
  if (!n || n <= 0) return "0 B";
  if (n < 1024) return Math.trunc(n) + " B";
  const units = ["B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"];
  let i = 0;
  let v = n;
  while (v >= 1024 && i < units.length - 1) { v /= 1024; i++; }
  return v.toFixed(1) + " " + units[i];
}

export function fmtETA(sec) {
  if (!sec || sec <= 0 || !isFinite(sec)) return "--";
  let total = Math.floor(sec);
  if (total === 0) total = 1;
  if (total < 60) return total + "s";
  if (total < 3600) {
    const m = Math.floor(total / 60);
    const s = total % 60;
    return m + "m" + String(s).padStart(2, "0") + "s";
  }
  if (total < 86400) {
    const h = Math.floor(total / 3600);
    const m = Math.floor((total % 3600) / 60);
    return h + "h" + String(m).padStart(2, "0") + "m";
  }
  const d = Math.floor(total / 86400);
  const h = Math.floor((total % 86400) / 3600);
  return d + "d" + String(h).padStart(2, "0") + "h";
}

export function computeETA(d) {
  if (d.status !== "active") return "--";
  if (d.eta_seconds > 0) return fmtETA(d.eta_seconds);
  if (d.download_speed > 0 && d.total_bytes > d.completed_bytes) {
    return fmtETA((d.total_bytes - d.completed_bytes) / d.download_speed);
  }
  return "--";
}

export function shortID(id) {
  if (!id) return "--";
  const clean = id.startsWith("aria2:") ? id.slice(6) : id;
  return clean.length > 10 ? clean.slice(0, 10) : clean;
}

export function isNarrow() {
  return window.innerWidth <= 820;
}

export function matchesTab(d, tab) {
  const t = tab || store.activeTab;
  if (t === "all") return true;
  if (t === "active") return d.status === "active" || d.status === "probing";
  if (t === "pending") return d.status === "queued" || d.status === "paused";
  if (t === "completed") return d.status === "completed";
  if (t === "failed") return d.status === "failed" || d.status === "canceled";
  return true;
}

export function getFilteredItems() {
  const q = store.searchQuery.trim().toLowerCase();
  const list = (store.state.downloads || []).filter(function (d) {
    if (!matchesTab(d, store.activeTab)) return false;
    if (!q) return true;
    return (d.title || "").toLowerCase().includes(q) ||
      (d.source || "").toLowerCase().includes(q) ||
      (d.id || "").toLowerCase().includes(q) ||
      (d.status || "").toLowerCase().includes(q) ||
      (d.category || "").toLowerCase().includes(q) ||
      (d.engine || "").toLowerCase().includes(q);
  });
  const dir = store.sortDesc ? -1 : 1;
  list.sort(function (a, b) {
    let cmp = 0;
    if (store.sortField === "name") {
      cmp = (a.title || a.source || "").localeCompare(b.title || b.source || "");
    } else if (store.sortField === "progress") {
      cmp = (a.progress || 0) - (b.progress || 0);
    } else if (store.sortField === "speed") {
      cmp = (a.download_speed || 0) - (b.download_speed || 0);
    } else if (store.sortField === "size") {
      const sizeA = Math.max(a.total_bytes || 0, a.completed_bytes || 0);
      const sizeB = Math.max(b.total_bytes || 0, b.completed_bytes || 0);
      cmp = sizeA - sizeB;
    } else if (store.sortField === "status") {
      cmp = (a.status || "").localeCompare(b.status || "");
    } else {
      cmp = String(a.created_at || a.id || "").localeCompare(String(b.created_at || b.id || ""));
    }
    return cmp * dir;
  });
  return list;
}

let lastAppliedTheme = "auto";

export function applyTheme(name) {
  lastAppliedTheme = name || "auto";
  const root = document.documentElement;
  const vars = [
    "--bg", "--sidebar-bg", "--panel", "--surface-high",
    "--border", "--text", "--muted", "--accent", "--accent2",
    "--accent-fg", "--danger", "--warn",
  ];
  const reg = store.themeRegistry;
  if (!name || name === "auto" || !reg || !reg.palettes || !reg.palettes[name]) {
    for (const v of vars) root.style.removeProperty(v);
    return;
  }
  const p = reg.palettes[name];
  const isLight = window.matchMedia && window.matchMedia("(prefers-color-scheme: light)").matches;
  const pick = function (slot) {
    if (!slot) return "";
    const val = isLight ? slot.light : slot.dark;
    return val && val.startsWith("#") ? val : "";
  };
  const mapping = {
    "--bg": pick(p.surface),
    "--sidebar-bg": pick(p.surface),
    "--panel": pick(p.elevated),
    "--surface-high": pick(p.surface_high),
    "--border": pick(p.border),
    "--text": pick(p.text),
    "--muted": pick(p.muted),
    "--accent": pick(p.success),
    "--accent2": pick(p.primary),
    "--accent-fg": pick(p.pill_fg),
    "--danger": pick(p.danger),
    "--warn": pick(p.warning),
  };
  for (const key of Object.keys(mapping)) {
    if (mapping[key]) root.style.setProperty(key, mapping[key]);
    else root.style.removeProperty(key);
  }
}

if (window.matchMedia) {
  const mql = window.matchMedia("(prefers-color-scheme: light)");
  const onSchemeChange = function () {
    if (lastAppliedTheme && lastAppliedTheme !== "auto") {
      applyTheme(lastAppliedTheme);
    }
  };
  if (typeof mql.addEventListener === "function") {
    mql.addEventListener("change", onSchemeChange);
  }
}
