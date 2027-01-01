export function makeProgressBar(d) {
  const prog = document.createElement("progress");
  prog.className = "row-progress " + (d.status || "");
  prog.max = 100;
  prog.value = Math.max(0, Math.min(100, d.progress || 0));
  return prog;
}

export function makeBtn(label, cls, onClick, stopProp) {
  const b = document.createElement("button");
  b.type = "button";
  b.className = "btn " + cls;
  b.textContent = label;
  b.addEventListener("click", function (ev) {
    if (stopProp) ev.stopPropagation();
    onClick();
  });
  return b;
}

export function formatSubfileSummary(subfiles) {
  const list = Array.isArray(subfiles) ? subfiles : [];
  const total = list.length;
  const allStreams = list.every(function (sf) {
    return sf && (sf.kind === "video" || sf.kind === "audio" || sf.kind === "subtitle");
  });
  const noun = allStreams ? "streams" : "files";
  const doneCount = list.filter(function (sf) {
    return sf && sf.status === "completed";
  }).length;
  if (doneCount > 0 && doneCount < total) {
    return doneCount + "/" + total + " " + noun;
  }
  return total + " " + noun;
}

export function splitFilePath(path) {
  let trimmed = String(path || "");
  while (trimmed.length > 1 && (trimmed.endsWith("/") || trimmed.endsWith("\\"))) {
    trimmed = trimmed.slice(0, -1);
  }
  const idx = Math.max(trimmed.lastIndexOf("/"), trimmed.lastIndexOf("\\"));
  if (idx < 0) {
    return { dir: "", name: trimmed };
  }
  if (idx === 0) {
    return { dir: trimmed.slice(0, 1), name: trimmed.slice(1) };
  }
  return { dir: trimmed.slice(0, idx), name: trimmed.slice(idx + 1) };
}

export function fmtTimestamp(iso) {
  if (!iso) return "";
  const dt = new Date(iso);
  if (isNaN(dt.getTime()) || dt.getUTCFullYear() < 1970) return "";
  const pad = function (n) { return String(n).padStart(2, "0"); };
  const now = new Date();
  const timePart = pad(dt.getHours()) + ":" + pad(dt.getMinutes()) + ":" + pad(dt.getSeconds());
  if (dt.getFullYear() === now.getFullYear() && dt.getMonth() === now.getMonth() && dt.getDate() === now.getDate()) {
    return timePart;
  }
  return dt.getFullYear() + "-" + pad(dt.getMonth() + 1) + "-" + pad(dt.getDate()) + " " + timePart;
}

export function fmtDurationMs(ms) {
  const secs = Math.floor(ms / 1000);
  if (secs <= 0) return "";
  if (secs < 60) return secs + "s";
  if (secs < 3600) {
    return Math.floor(secs / 60) + "m " + String(secs % 60).padStart(2, "0") + "s";
  }
  if (secs < 86400) {
    return Math.floor(secs / 3600) + "h " + String(Math.floor((secs % 3600) / 60)).padStart(2, "0") + "m";
  }
  return Math.floor(secs / 86400) + "d " + String(Math.floor((secs % 86400) / 3600)).padStart(2, "0") + "h";
}
