import {
  TAB_LABELS,
  availableActions,
  store,
  fmtBytes,
  computeETA,
  isNarrow,
  matchesTab,
  getFilteredItems,
} from "./state.js";
import {
  makeProgressBar,
  makeBtn,
  formatSubfileSummary,
} from "./helpers.js";
import {
  renderInspector as renderInspectorBody,
} from "./inspector.js";

export { makeBtn };

export const dom = {
  workspace: document.getElementById("workspace"),
  listEl: document.getElementById("list"),
  statsBar: document.getElementById("statsBar"),
  connBadge: document.getElementById("connBadge"),
  connDot: document.getElementById("connDot"),
  errorBanner: document.getElementById("errorBanner"),
  ytdlpUpdateBanner: document.getElementById("ytdlpUpdateBanner"),
  ytdlpUpdateText: document.getElementById("ytdlpUpdateText"),
  ytdlpUpdateBtn: document.getElementById("ytdlpUpdateBtn"),
  ytdlpDismissBtn: document.getElementById("ytdlpDismissBtn"),
  viewTitle: document.getElementById("viewTitle"),
  viewCount: document.getElementById("viewCount"),
  viewSummary: document.getElementById("viewSummary"),
  aria2Health: document.getElementById("aria2Health"),
  ytdlpHealth: document.getElementById("ytdlpHealth"),
  ffmpegHealth: document.getElementById("ffmpegHealth"),
  inspectorBody: document.getElementById("inspectorBody"),
  searchInput: document.getElementById("searchInput"),
  sortSelect: document.getElementById("sortSelect"),
  sortDirBtn: document.getElementById("sortDirBtn"),
  retryAllBtn: document.getElementById("retryAllBtn"),
  clearScopeSelect: document.getElementById("clearScopeSelect"),
  clearBtn: document.getElementById("clearBtn"),
  themeSelect: document.getElementById("themeSelect"),
  addDialog: document.getElementById("addDialog"),
  addError: document.getElementById("addError"),
  urlInput: document.getElementById("urlInput"),
  engineSelect: document.getElementById("engineSelect"),
  tokenDialog: document.getElementById("tokenDialog"),
  tokenInput: document.getElementById("tokenInput"),
  paletteDialog: document.getElementById("paletteDialog"),
  paletteInput: document.getElementById("paletteInput"),
  paletteList: document.getElementById("paletteList"),
  deleteDialog: document.getElementById("deleteDialog"),
  deleteTarget: document.getElementById("deleteTarget"),
  deleteFilesCheck: document.getElementById("deleteFilesCheck"),
};

let actionHandler = function () {};
let deleteHandler = function () {};

export function setActionHandler(fn) {
  actionHandler = typeof fn === "function" ? fn : function () {};
}

export function setDeleteHandler(fn) {
  deleteHandler = typeof fn === "function" ? fn : function () {};
}

export function setConnState(label, ok) {
  dom.connBadge.textContent = label;
  dom.connBadge.classList.toggle("ok", Boolean(ok));
  dom.connDot.classList.toggle("ok", Boolean(ok));
}

export function showError(msg) {
  if (!msg) {
    dom.errorBanner.textContent = "";
    dom.errorBanner.classList.add("hidden");
    return;
  }
  dom.errorBanner.textContent = msg;
  dom.errorBanner.classList.remove("hidden");
}

export function applyLayoutClasses() {
  if (isNarrow()) {
    dom.workspace.classList.toggle("mobile-sidebar", store.sidebarOpen);
    dom.workspace.classList.toggle("mobile-inspector", store.inspectorOpen);
    dom.workspace.classList.remove("sidebar-collapsed", "inspector-collapsed");
  } else {
    dom.workspace.classList.remove("mobile-sidebar", "mobile-inspector");
    dom.workspace.classList.toggle("sidebar-collapsed", !store.sidebarOpen);
    dom.workspace.classList.toggle("inspector-collapsed", !store.inspectorOpen);
  }
}

export function selectTab(tab) {
  store.activeTab = tab;
  document.querySelectorAll(".nav-item").forEach(function (b) {
    const isAct = b.getAttribute("data-tab") === tab;
    b.classList.toggle("active", isAct);
    b.setAttribute("aria-selected", isAct ? "true" : "false");
  });
  render();
}

export function renderHealth() {
  const h = store.state.health || {};
  const setEngine = function (el, ok) {
    if (ok === true) {
      el.textContent = "ready";
      el.className = "engine-state ok";
    } else if (ok === false) {
      el.textContent = "missing";
      el.className = "engine-state bad";
    } else {
      el.textContent = "-";
      el.className = "engine-state";
    }
  };
  setEngine(dom.aria2Health, h.aria2_available);
  setEngine(dom.ytdlpHealth, h.ytdlp_available);
  if (dom.ffmpegHealth) setEngine(dom.ffmpegHealth, h.ffmpeg_available);
  if (dom.ytdlpUpdateBanner) {
    const updating = Boolean(h.ytdlp_updating || store.ytdlpUpdatingLocal);
    const available = Boolean(h.ytdlp_update_available && !store.ytdlpBannerDismissed);
    if (updating || available) {
      dom.ytdlpUpdateBanner.classList.remove("hidden");
      if (dom.ytdlpUpdateText) {
        if (updating) {
          dom.ytdlpUpdateText.textContent = "Updating yt-dlp...";
        } else if (h.ytdlp_latest_version) {
          dom.ytdlpUpdateText.textContent = "yt-dlp " + h.ytdlp_latest_version + " available";
        } else {
          dom.ytdlpUpdateText.textContent = "yt-dlp update available";
        }
      }
      if (dom.ytdlpUpdateBtn) {
        dom.ytdlpUpdateBtn.disabled = updating;
        dom.ytdlpUpdateBtn.textContent = updating ? "Updating..." : "Update yt-dlp";
      }
      if (dom.ytdlpDismissBtn) {
        dom.ytdlpDismissBtn.classList.toggle("hidden", updating);
      }
    } else {
      dom.ytdlpUpdateBanner.classList.add("hidden");
    }
  }
}

export function renderCounts() {
  const all = store.state.downloads || [];
  const counts = { all: all.length, active: 0, pending: 0, completed: 0, failed: 0 };
  for (const d of all) {
    if (matchesTab(d, "active")) counts.active++;
    if (matchesTab(d, "pending")) counts.pending++;
    if (matchesTab(d, "completed")) counts.completed++;
    if (matchesTab(d, "failed")) counts.failed++;
  }
  Object.keys(counts).forEach(function (k) {
    const el = document.querySelector('[data-count="' + k + '"]');
    if (el) el.textContent = String(counts[k]);
  });
  dom.retryAllBtn.disabled = counts.failed === 0;
  dom.clearBtn.disabled = (counts.completed + counts.failed) === 0;
  return counts;
}

export function renderInspector(selected) {
  renderInspectorBody(dom.inspectorBody, selected, actionHandler, deleteHandler);
}

function buildRow(d, isSelected) {
  const row = document.createElement("div");
  row.className = "dl-row" + (isSelected ? " selected" : "");
  row.setAttribute("role", "option");
  row.setAttribute("aria-selected", isSelected ? "true" : "false");
  row.addEventListener("click", function () {
    store.selectedId = d.id;
    if (isNarrow()) store.inspectorOpen = true;
    applyLayoutClasses();
    render();
  });

  const stCol = document.createElement("div");
  stCol.className = "col-status";
  const dot = document.createElement("span");
  dot.className = "nav-dot dot-" + (d.status || "all");
  dot.title = d.status || "unknown";
  stCol.appendChild(dot);

  const nameCol = document.createElement("div");
  nameCol.className = "col-name";
  const title = document.createElement("div");
  title.className = "row-title";
  const titleText = document.createElement("span");
  titleText.className = "row-title-text";
  titleText.textContent = d.title || d.source || d.id;
  title.appendChild(titleText);
  if (Array.isArray(d.subfiles) && d.subfiles.length > 1) {
    const sfBtn = document.createElement("button");
    sfBtn.type = "button";
    sfBtn.className = "subfile-pill";
    if (d.subfiles.every(function (sf) { return sf.status === "completed"; })) {
      sfBtn.classList.add("done");
    }
    sfBtn.textContent = formatSubfileSummary(d.subfiles);
    sfBtn.title = "View " + sfBtn.textContent;
    sfBtn.addEventListener("click", function (ev) {
      ev.stopPropagation();
      store.selectedId = d.id;
      store.inspectorTab = "files";
      store.inspectorOpen = true;
      applyLayoutClasses();
      render();
    });
    title.appendChild(sfBtn);
  }
  const sub = document.createElement("div");
  sub.className = "row-sub";
  const subParts = [d.engine || "auto"];
  if (d.category) subParts.push(d.category);
  if (d.error_message) subParts.push(d.error_message);
  sub.textContent = subParts.join(" \u00b7 ");
  nameCol.appendChild(title);
  nameCol.appendChild(sub);

  const progCol = document.createElement("div");
  progCol.className = "col-progress";
  const prog = makeProgressBar(d);
  const pct = document.createElement("span");
  pct.className = "pct-label";
  pct.textContent = (d.progress || 0).toFixed(1) + "%";
  progCol.appendChild(prog);
  progCol.appendChild(pct);

  const speedCol = document.createElement("div");
  speedCol.className = "col-speed";
  speedCol.textContent = d.download_speed > 0 ? fmtBytes(d.download_speed) + "/s" : "-";

  const sizeCol = document.createElement("div");
  sizeCol.className = "col-size";
  sizeCol.textContent = d.total_bytes > 0
    ? fmtBytes(d.completed_bytes || 0) + "/" + fmtBytes(d.total_bytes)
    : fmtBytes(d.completed_bytes || 0);

  const etaCol = document.createElement("div");
  etaCol.className = "col-eta";
  etaCol.textContent = computeETA(d);

  const actCol = document.createElement("div");
  actCol.className = "col-actions";
  const rowAvail = availableActions(d.status);
  if (rowAvail.primary) {
    actCol.appendChild(makeBtn(rowAvail.primaryLabel, "secondary mini", function () { actionHandler(d.id, rowAvail.primary); }, true));
  }
  actCol.appendChild(makeBtn("Delete", "danger mini", function () { deleteHandler(d); }, true));

  row.appendChild(stCol);
  row.appendChild(nameCol);
  row.appendChild(progCol);
  row.appendChild(speedCol);
  row.appendChild(sizeCol);
  row.appendChild(etaCol);
  row.appendChild(actCol);
  return row;
}

export function render() {
  const s = store.state.stats || {};
  dom.statsBar.textContent =
    fmtBytes(s.download_speed || 0) + "/s | " +
    (s.active_count || 0) + " running | " +
    (s.queued_count || 0) + " pending";

  renderHealth();
  const counts = renderCounts();
  const items = getFilteredItems();

  dom.viewTitle.textContent = TAB_LABELS[store.activeTab] || "All";
  dom.viewCount.textContent = String(items.length);
  dom.viewSummary.textContent = (counts.active > 0 || counts.pending > 0)
    ? counts.active + " running \u00b7 " + counts.pending + " pending"
    : "";
  dom.sortDirBtn.textContent = store.sortDesc ? "v" : "^";

  if (items.length > 0 && !items.some(function (d) { return d.id === store.selectedId; })) {
    store.selectedId = items[0].id;
  } else if (items.length === 0) {
    store.selectedId = "";
  }

  dom.listEl.textContent = "";
  if (!items.length) {
    const empty = document.createElement("div");
    empty.className = "empty";
    empty.textContent = "No matching downloads";
    dom.listEl.appendChild(empty);
    renderInspector(null);
    return;
  }

  let selectedItem = null;
  for (const d of items) {
    const isSelected = d.id === store.selectedId;
    if (isSelected) selectedItem = d;
    dom.listEl.appendChild(buildRow(d, isSelected));
  }

  renderInspector(selectedItem);
}

export function moveSelection(delta) {
  const items = getFilteredItems();
  if (!items.length) return;
  const idx = items.findIndex(function (d) { return d.id === store.selectedId; });
  const next = idx < 0 ? 0 : Math.max(0, Math.min(items.length - 1, idx + delta));
  store.selectedId = items[next].id;
  render();
}
