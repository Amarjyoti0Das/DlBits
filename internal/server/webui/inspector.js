import {
  ACTIONS,
  availableActions,
  store,
  fmtBytes,
  computeETA,
  shortID,
} from "./state.js";
import {
  makeProgressBar,
  makeBtn,
  formatSubfileSummary,
  splitFilePath,
  fmtTimestamp,
  fmtDurationMs,
} from "./helpers.js";

function renderOverviewTab(container, selected) {
  const statsGrid = document.createElement("div");
  statsGrid.className = "inspector-stats-grid";
  const addStat = function (k, v) {
    const card = document.createElement("div");
    card.className = "inspector-stat-card";
    const keyEl = document.createElement("div");
    keyEl.className = "inspector-stat-label";
    keyEl.textContent = k;
    const valEl = document.createElement("div");
    valEl.className = "inspector-stat-val";
    valEl.textContent = v || "-";
    card.appendChild(keyEl);
    card.appendChild(valEl);
    statsGrid.appendChild(card);
  };
  const sizeVal = selected.total_bytes > 0
    ? fmtBytes(selected.completed_bytes || 0) + " / " + fmtBytes(selected.total_bytes)
    : fmtBytes(selected.completed_bytes || 0);
  addStat("Size", sizeVal);
  addStat("ETA", computeETA(selected));
  addStat("Download", selected.download_speed > 0 ? fmtBytes(selected.download_speed) + "/s" : "0 B/s");
  if (selected.upload_speed > 0 || selected.seeders > 0 || selected.peers > 0) {
    addStat("Upload", selected.upload_speed > 0 ? fmtBytes(selected.upload_speed) + "/s" : "0 B/s");
  }
  if (selected.seeders > 0 || selected.peers > 0) {
    addStat("Seed / Peer", (selected.seeders || 0) + " / " + (selected.peers || 0));
  }
  if (selected.connections > 0) {
    addStat("Connections", String(selected.connections));
  }
  container.appendChild(statsGrid);

  const grid = document.createElement("div");
  grid.className = "meta-grid";
  const addMeta = function (k, v) {
    const keyEl = document.createElement("div");
    keyEl.className = "meta-key";
    keyEl.textContent = k;
    const valEl = document.createElement("div");
    valEl.className = "meta-val";
    valEl.textContent = v || "-";
    grid.appendChild(keyEl);
    grid.appendChild(valEl);
  };
  addMeta("Engine", selected.engine || "auto");
  if (selected.category) addMeta("Category", selected.category);
  if (selected.format) addMeta("Format", selected.format);
  if (selected.source_kind) addMeta("Source kind", selected.source_kind);
  if (selected.external_id) addMeta("External ID", selected.external_id);
  const addedLabel = fmtTimestamp(selected.added_at);
  const updatedLabel = fmtTimestamp(selected.updated_at);
  if (addedLabel) addMeta("Added", addedLabel);
  if (updatedLabel) addMeta("Updated", updatedLabel);
  if (selected.added_at && selected.updated_at) {
    const addedMs = new Date(selected.added_at).getTime();
    const updatedMs = new Date(selected.updated_at).getTime();
    if (!isNaN(addedMs) && !isNaN(updatedMs) && updatedMs > addedMs) {
      const dur = fmtDurationMs(updatedMs - addedMs);
      if (dur) addMeta("Duration", dur);
    }
  }
  addMeta("Save to", selected.output_path || selected.save_dir || selected.dir || "-");
  addMeta("Source", selected.source || "-");
  container.appendChild(grid);
}

function renderFilesTab(container, selected) {
  const subfiles = Array.isArray(selected.subfiles) ? selected.subfiles : [];
  const files = Array.isArray(selected.files) ? selected.files : [];
  if (!subfiles.length && !files.length) {
    const empty = document.createElement("div");
    empty.className = "inspector-empty";
    empty.textContent = "No files reported yet.";
    container.appendChild(empty);
    return;
  }

  if (subfiles.length) {
    const card = document.createElement("div");
    card.className = "inspector-section-card";
    const hdr = document.createElement("div");
    hdr.className = "inspector-section-hdr";
    const hdrTitle = document.createElement("span");
    hdrTitle.textContent = formatSubfileSummary(subfiles);
    const doneCount = subfiles.filter(function (sf) { return sf && sf.status === "completed"; }).length;
    const hdrCount = document.createElement("span");
    hdrCount.className = "tab-count" + (doneCount === subfiles.length ? " done" : "");
    hdrCount.textContent = doneCount + "/" + subfiles.length + " done";
    hdr.appendChild(hdrTitle);
    hdr.appendChild(hdrCount);
    card.appendChild(hdr);

    const list = document.createElement("div");
    list.className = "subfile-list";
    for (const sf of subfiles) {
      const row = document.createElement("div");
      row.className = "subfile-row";
      const top = document.createElement("div");
      top.className = "subfile-top";
      const dot = document.createElement("span");
      dot.className = "nav-dot dot-" + (sf.status || "all");
      const name = document.createElement("span");
      name.className = "subfile-title";
      name.textContent = sf.title || sf.path || "file";
      const pct = document.createElement("span");
      pct.className = "subfile-pct";
      const pctVal = Math.max(0, Math.min(100, sf.progress || 0));
      pct.textContent = pctVal.toFixed(0) + "%";
      top.appendChild(dot);
      top.appendChild(name);
      if (sf.kind) {
        const kind = document.createElement("span");
        kind.className = "subfile-kind";
        kind.textContent = sf.kind;
        top.appendChild(kind);
      }
      top.appendChild(pct);
      row.appendChild(top);

      const bar = document.createElement("progress");
      bar.className = "row-progress subfile-progress " + (sf.status || "");
      bar.max = 100;
      bar.value = pctVal;
      row.appendChild(bar);

      const metaParts = [];
      if (sf.total_bytes > 0) {
        metaParts.push(fmtBytes(sf.completed_bytes || 0) + " / " + fmtBytes(sf.total_bytes));
      } else if (sf.completed_bytes > 0) {
        metaParts.push(fmtBytes(sf.completed_bytes));
      }
      if (sf.status === "active" && sf.download_speed > 0) {
        metaParts.push("\u2193 " + fmtBytes(sf.download_speed) + "/s");
      }
      if (sf.status === "active" && sf.eta > 0) {
        const etaLabel = fmtDurationMs(sf.eta / 1000000);
        if (etaLabel) {
          metaParts.push("ETA " + etaLabel);
        }
      }
      if (metaParts.length) {
        const meta = document.createElement("div");
        meta.className = "subfile-meta";
        meta.textContent = metaParts.join(" \u00b7 ");
        row.appendChild(meta);
      }
      list.appendChild(row);
    }
    card.appendChild(list);
    container.appendChild(card);
  }

  if (files.length) {
    const card = document.createElement("div");
    card.className = "inspector-section-card";
    const hdr = document.createElement("div");
    hdr.className = "inspector-section-hdr";
    const hdrTitle = document.createElement("span");
    hdrTitle.textContent = "Output files";
    const hdrCount = document.createElement("span");
    hdrCount.className = "tab-count";
    hdrCount.textContent = String(files.length);
    hdr.appendChild(hdrTitle);
    hdr.appendChild(hdrCount);
    card.appendChild(hdr);

    const list = document.createElement("div");
    list.className = "output-file-list";
    for (const f of files) {
      const parts = splitFilePath(f);
      const row = document.createElement("div");
      row.className = "output-file-item";
      const textWrap = document.createElement("div");
      textWrap.className = "output-file-text";
      const nameEl = document.createElement("div");
      nameEl.className = "output-file-name";
      nameEl.textContent = parts.name;
      textWrap.appendChild(nameEl);
      if (parts.dir) {
        const dirEl = document.createElement("div");
        dirEl.className = "output-file-dir";
        dirEl.textContent = parts.dir;
        textWrap.appendChild(dirEl);
      }
      const copyBtn = makeBtn("Copy", "secondary mini", function () {
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(f).catch(function () {});
        }
      }, false);
      row.appendChild(textWrap);
      row.appendChild(copyBtn);
      list.appendChild(row);
    }
    card.appendChild(list);
    container.appendChild(card);
  }
}

function logLineClass(line) {
  const lower = String(line || "").toLowerCase();
  if (lower.includes("error") || lower.includes("fatal") || lower.includes("failed")) {
    return "log-line log-line-error";
  }
  if (lower.includes("warn") || lower.includes("warning")) {
    return "log-line log-line-warn";
  }
  return "log-line";
}

function renderLogsTab(container, selected) {
  const logs = Array.isArray(selected.log_tail) ? selected.log_tail : [];
  if (!logs.length) {
    const empty = document.createElement("div");
    empty.className = "inspector-empty";
    empty.textContent = "No log output yet.";
    container.appendChild(empty);
    return;
  }
  const hdr = document.createElement("div");
  hdr.className = "inspector-section-hdr";
  const lbl = document.createElement("span");
  const filterInput = document.createElement("input");
  filterInput.type = "search";
  filterInput.className = "inspector-log-filter";
  filterInput.placeholder = "Filter logs...";
  filterInput.value = store.inspectorLogFilter || "";

  const logBox = document.createElement("div");
  logBox.className = "inspector-logs";

  const drawLines = function () {
    const q = (filterInput.value || "").trim().toLowerCase();
    store.inspectorLogFilter = filterInput.value || "";
    const shown = q ? logs.filter(function (l) { return String(l).toLowerCase().includes(q); }) : logs;
    lbl.textContent = q ? "Logs (" + shown.length + "/" + logs.length + ")" : "Logs (" + logs.length + ")";
    logBox.textContent = "";
    if (!shown.length) {
      const empty = document.createElement("div");
      empty.className = "inspector-empty";
      empty.textContent = "No matching log lines.";
      logBox.appendChild(empty);
      return;
    }
    for (const line of shown) {
      const el = document.createElement("div");
      el.className = logLineClass(line);
      el.textContent = line;
      logBox.appendChild(el);
    }
  };

  const copyBtn = makeBtn("Copy", "secondary mini", function () {
    const q = (filterInput.value || "").trim().toLowerCase();
    const shown = q ? logs.filter(function (l) { return String(l).toLowerCase().includes(q); }) : logs;
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(shown.join("\n")).catch(function () {});
    }
  }, false);

  filterInput.addEventListener("input", drawLines);
  hdr.appendChild(lbl);
  hdr.appendChild(copyBtn);
  container.appendChild(hdr);
  container.appendChild(filterInput);
  container.appendChild(logBox);
  drawLines();
}

export function renderInspector(container, selected, onAction, onDelete) {
  container.textContent = "";
  if (!selected) {
    const empty = document.createElement("div");
    empty.className = "inspector-empty";
    empty.textContent = "Select a download to inspect progress, metadata, and actions.";
    container.appendChild(empty);
    return;
  }

  const title = document.createElement("h2");
  title.className = "inspector-title";
  title.textContent = selected.title || selected.source || selected.id;
  container.appendChild(title);

  const statusRow = document.createElement("div");
  statusRow.className = "meter-row";
  const pill = document.createElement("span");
  pill.className = "status-pill " + (selected.status || "");
  pill.textContent = (selected.status || "unknown").toUpperCase();
  const idLabel = document.createElement("span");
  idLabel.textContent = "#" + shortID(selected.id);
  statusRow.appendChild(pill);
  statusRow.appendChild(idLabel);
  container.appendChild(statusRow);

  const meter = document.createElement("div");
  meter.className = "inspector-meter";
  const prog = makeProgressBar(selected);
  const meterStats = document.createElement("div");
  meterStats.className = "meter-row";
  const pct = document.createElement("span");
  pct.textContent = (selected.progress || 0).toFixed(1) + "%";
  const spd = document.createElement("span");
  spd.textContent = selected.download_speed > 0 ? fmtBytes(selected.download_speed) + "/s" : "-";
  const eta = document.createElement("span");
  eta.textContent = "ETA " + computeETA(selected);
  meterStats.appendChild(pct);
  meterStats.appendChild(spd);
  meterStats.appendChild(eta);
  meter.appendChild(prog);
  meter.appendChild(meterStats);
  container.appendChild(meter);

  const actions = document.createElement("div");
  actions.className = "inspector-actions";
  const avail = availableActions(selected.status);
  if (avail.primary) {
    const cls = avail.primary === ACTIONS.pause ? "secondary compact" : "primary compact";
    actions.appendChild(makeBtn(avail.primaryLabel, cls, function () { onAction(selected.id, avail.primary); }, false));
  }
  if (avail.canCancel) {
    actions.appendChild(makeBtn("Cancel", "secondary compact", function () { onAction(selected.id, ACTIONS.cancel); }, false));
  }
  actions.appendChild(makeBtn("Delete", "danger compact", function () { onDelete(selected); }, false));
  container.appendChild(actions);

  if (selected.error_message) {
    const err = document.createElement("div");
    err.className = "inspector-error";
    err.textContent = selected.error_message;
    container.appendChild(err);
  }

  const subfilesCount = Array.isArray(selected.subfiles) ? selected.subfiles.length : 0;
  const filesCount = Array.isArray(selected.files) ? selected.files.length : 0;
  const activeTab = store.inspectorTab === "files" ? "files" : "overview";

  const tabs = [
    { id: "overview", label: "Overview", count: 0 },
    { id: "files", label: "Files", count: subfilesCount > 0 ? subfilesCount : filesCount },
  ];

  const tabBar = document.createElement("div");
  tabBar.className = "inspector-tabs";
  tabBar.setAttribute("role", "tablist");
  for (const t of tabs) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "inspector-tab" + (activeTab === t.id ? " active" : "");
    btn.setAttribute("role", "tab");
    btn.setAttribute("aria-selected", activeTab === t.id ? "true" : "false");
    const text = document.createElement("span");
    text.textContent = t.label;
    btn.appendChild(text);
    if (t.count > 0) {
      const badge = document.createElement("span");
      badge.className = "tab-count";
      badge.textContent = String(t.count);
      btn.appendChild(badge);
    }
    btn.addEventListener("click", function () {
      store.inspectorTab = t.id;
      renderInspector(container, selected, onAction, onDelete);
    });
    tabBar.appendChild(btn);
  }
  container.appendChild(tabBar);

  const tabBody = document.createElement("div");
  tabBody.className = "inspector-tab-body";
  if (activeTab === "files") {
    renderFilesTab(tabBody, selected);
  } else {
    renderOverviewTab(tabBody, selected);
  }
  container.appendChild(tabBody);
}
