import {
  ACTIONS,
  TAB_LABELS,
  store,
  getToken,
  setToken,
  setSavedTheme,
  applyTheme,
} from "./state.js";
import { dom, applyLayoutClasses, selectTab, showError } from "./render.js";
import {
  runAction,
  runRetryAll,
  runClearAll,
  submitAddDownload,
  connectSSE,
  loadSnapshot,
  loadThemes,
} from "./api.js";

let pendingDeleteId = "";

export function buildPaletteCommands() {
  const cmds = [
    { label: "Add download", group: "Action", run: openAddDialog },
    { label: "Toggle sidebar", group: "View", run: function () { store.sidebarOpen = !store.sidebarOpen; applyLayoutClasses(); } },
    { label: "Toggle inspector", group: "View", run: function () { store.inspectorOpen = !store.inspectorOpen; applyLayoutClasses(); } },
    { label: "Retry failed downloads", group: "Action", run: runRetryAll },
    {
      label: "Clear finished downloads",
      group: "Action",
      run: function () {
        const scope = dom.clearScopeSelect ? dom.clearScopeSelect.value : "all";
        runClearAll(scope);
      },
    },
    { label: "Configure Bearer token", group: "Auth", run: openTokenDialog },
  ];
  Object.keys(TAB_LABELS).forEach(function (tab) {
    cmds.push({
      label: "View: " + TAB_LABELS[tab],
      group: "Navigate",
      run: function () { selectTab(tab); },
    });
  });
  const reg = store.themeRegistry;
  if (reg && Array.isArray(reg.order)) {
    for (const name of reg.order) {
      cmds.push({
        label: "Theme: " + name,
        group: "Theme",
        run: function () {
          dom.themeSelect.value = name;
          setSavedTheme(name);
          applyTheme(name);
        },
      });
    }
  }
  return cmds;
}

export function renderPalette() {
  const q = dom.paletteInput.value.trim().toLowerCase();
  store.filteredPalette = buildPaletteCommands().filter(function (c) {
    return !q || c.label.toLowerCase().includes(q) || c.group.toLowerCase().includes(q);
  });
  if (store.paletteIndex >= store.filteredPalette.length) {
    store.paletteIndex = Math.max(0, store.filteredPalette.length - 1);
  }
  dom.paletteList.textContent = "";
  store.filteredPalette.forEach(function (cmd, idx) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "palette-item" + (idx === store.paletteIndex ? " active" : "");
    const label = document.createElement("span");
    label.textContent = cmd.label;
    const grp = document.createElement("span");
    grp.className = "palette-group";
    grp.textContent = cmd.group;
    btn.appendChild(label);
    btn.appendChild(grp);
    btn.addEventListener("click", function () {
      dom.paletteDialog.close();
      cmd.run();
    });
    dom.paletteList.appendChild(btn);
  });
}

export function openPalette() {
  dom.paletteInput.value = "";
  store.paletteIndex = 0;
  renderPalette();
  dom.paletteDialog.showModal();
  dom.paletteInput.focus();
}

export function openAddDialog() {
  if (dom.addError) {
    dom.addError.textContent = "";
    dom.addError.classList.add("hidden");
  }
  dom.addDialog.showModal();
  dom.urlInput.focus();
}

export function openTokenDialog() {
  dom.tokenInput.value = getToken();
  dom.tokenDialog.showModal();
}

export function openDeleteDialog(dl) {
  if (!dl || !dom.deleteDialog) return;
  pendingDeleteId = dl.id;
  if (dom.deleteTarget) {
    dom.deleteTarget.textContent = "Remove " + (dl.title || dl.source || dl.id) + "?";
  }
  if (dom.deleteFilesCheck) {
    const canDelete = dl.can_delete_files !== false;
    dom.deleteFilesCheck.checked = false;
    dom.deleteFilesCheck.disabled = !canDelete;
  }
  dom.deleteDialog.showModal();
}

export function bindModalEvents() {
  document.getElementById("paletteTriggerBtn").addEventListener("click", openPalette);
  document.getElementById("openAddBtn").addEventListener("click", openAddDialog);
  document.getElementById("closeAddBtn").addEventListener("click", function () { dom.addDialog.close(); });
  document.getElementById("cancelAddBtn").addEventListener("click", function () { dom.addDialog.close(); });
  const closeDeleteBtn = document.getElementById("closeDeleteBtn");
  if (closeDeleteBtn) {
    closeDeleteBtn.addEventListener("click", function () { dom.deleteDialog.close(); });
  }
  const cancelDeleteBtn = document.getElementById("cancelDeleteBtn");
  if (cancelDeleteBtn) {
    cancelDeleteBtn.addEventListener("click", function () { dom.deleteDialog.close(); });
  }
  const deleteForm = document.getElementById("deleteForm");
  if (deleteForm) {
    deleteForm.addEventListener("submit", async function (ev) {
      ev.preventDefault();
      const id = pendingDeleteId;
      pendingDeleteId = "";
      const deleteFiles = Boolean(dom.deleteFilesCheck && dom.deleteFilesCheck.checked);
      dom.deleteDialog.close();
      if (id) {
        await runAction(id, ACTIONS.delete, { delete_files: deleteFiles });
      }
    });
  }

  document.getElementById("addForm").addEventListener("submit", async function (ev) {
    ev.preventDefault();
    const input = dom.urlInput.value.trim();
    if (!input) return;
    if (dom.addError) {
      dom.addError.textContent = "";
      dom.addError.classList.add("hidden");
    }
    try {
      await submitAddDownload(input, dom.engineSelect.value);
      dom.urlInput.value = "";
      dom.addDialog.close();
    } catch (e) {
      if (dom.addError) {
        dom.addError.textContent = e.message;
        dom.addError.classList.remove("hidden");
      } else {
        showError(e.message);
      }
    }
  });

  document.getElementById("tokenBtn").addEventListener("click", openTokenDialog);
  const cancelTokenBtn = document.getElementById("cancelTokenBtn");
  if (cancelTokenBtn) {
    cancelTokenBtn.addEventListener("click", function () { dom.tokenDialog.close(); });
  }

  document.getElementById("tokenForm").addEventListener("submit", function (ev) {
    ev.preventDefault();
    setToken(dom.tokenInput.value.trim());
    dom.tokenDialog.close();
    connectSSE();
    loadSnapshot();
    loadThemes();
  });

  dom.paletteInput.addEventListener("input", function () {
    store.paletteIndex = 0;
    renderPalette();
  });

  dom.paletteInput.addEventListener("keydown", function (ev) {
    const list = store.filteredPalette;
    if (ev.key === "ArrowDown") {
      ev.preventDefault();
      if (list.length) {
        store.paletteIndex = (store.paletteIndex + 1) % list.length;
        renderPalette();
      }
    } else if (ev.key === "ArrowUp") {
      ev.preventDefault();
      if (list.length) {
        store.paletteIndex = (store.paletteIndex - 1 + list.length) % list.length;
        renderPalette();
      }
    } else if (ev.key === "Enter") {
      ev.preventDefault();
      const cmd = list[store.paletteIndex];
      if (cmd) {
        dom.paletteDialog.close();
        cmd.run();
      }
    }
  });
}
