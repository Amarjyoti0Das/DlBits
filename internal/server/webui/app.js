import {
  ACTIONS,
  availableActions,
  store,
  isNarrow,
  setSavedTheme,
  applyTheme,
  getFilteredItems,
} from "./state.js";
import {
  dom,
  setActionHandler,
  setDeleteHandler,
  applyLayoutClasses,
  selectTab,
  render,
  moveSelection,
} from "./render.js";
import {
  runAction,
  runRetryAll,
  runClearAll,
  runUpdateYtDlp,
  loadSnapshot,
  loadThemes,
  connectSSE,
} from "./api.js";
import {
  openPalette,
  openAddDialog,
  openDeleteDialog,
  bindModalEvents,
} from "./modals.js";

setActionHandler(runAction);
setDeleteHandler(openDeleteDialog);

document.getElementById("sidebarToggleBtn").addEventListener("click", function () {
  store.sidebarOpen = !store.sidebarOpen;
  if (isNarrow() && store.sidebarOpen) store.inspectorOpen = false;
  applyLayoutClasses();
});

document.getElementById("inspectorToggleBtn").addEventListener("click", function () {
  store.inspectorOpen = !store.inspectorOpen;
  if (isNarrow() && store.inspectorOpen) store.sidebarOpen = false;
  applyLayoutClasses();
});

document.getElementById("closeInspectorBtn").addEventListener("click", function () {
  store.inspectorOpen = false;
  applyLayoutClasses();
});

document.querySelectorAll(".nav-item").forEach(function (btn) {
  btn.addEventListener("click", function () {
    selectTab(btn.getAttribute("data-tab") || "all");
    if (isNarrow()) {
      store.sidebarOpen = false;
      applyLayoutClasses();
    }
  });
});

dom.searchInput.addEventListener("input", function () {
  store.searchQuery = dom.searchInput.value;
  render();
});

dom.sortSelect.addEventListener("change", function () {
  store.sortField = dom.sortSelect.value;
  render();
});

dom.sortDirBtn.addEventListener("click", function () {
  store.sortDesc = !store.sortDesc;
  render();
});

dom.retryAllBtn.addEventListener("click", runRetryAll);
dom.clearBtn.addEventListener("click", function () {
  const scope = dom.clearScopeSelect ? dom.clearScopeSelect.value : "all";
  runClearAll(scope);
});

if (dom.ytdlpUpdateBtn) {
  dom.ytdlpUpdateBtn.addEventListener("click", runUpdateYtDlp);
}
if (dom.ytdlpDismissBtn) {
  dom.ytdlpDismissBtn.addEventListener("click", function () {
    store.ytdlpBannerDismissed = true;
    render();
  });
}

dom.themeSelect.addEventListener("change", function () {
  const val = dom.themeSelect.value;
  setSavedTheme(val);
  applyTheme(val);
});

bindModalEvents();

document.addEventListener("keydown", function (ev) {
  const tag = (document.activeElement && document.activeElement.tagName) || "";
  const inInput = tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT";
  if ((ev.ctrlKey || ev.metaKey) && ev.key.toLowerCase() === "k") {
    ev.preventDefault();
    if (dom.paletteDialog.open) dom.paletteDialog.close();
    else openPalette();
    return;
  }
  if (dom.addDialog.open || dom.tokenDialog.open || dom.paletteDialog.open || (dom.deleteDialog && dom.deleteDialog.open)) {
    return;
  }
  if (ev.key === "Escape" && inInput && document.activeElement === dom.searchInput) {
    dom.searchInput.value = "";
    store.searchQuery = "";
    dom.searchInput.blur();
    render();
    return;
  }
  if (inInput) return;

  if (ev.key === "/" || ((ev.ctrlKey || ev.metaKey) && ev.key.toLowerCase() === "f")) {
    ev.preventDefault();
    dom.searchInput.focus();
  } else if (ev.key === "j" || ev.key === "ArrowDown") {
    ev.preventDefault();
    moveSelection(1);
  } else if (ev.key === "k" || ev.key === "ArrowUp") {
    ev.preventDefault();
    moveSelection(-1);
  } else if (ev.key === "g" || ev.key === "Home") {
    const items = getFilteredItems();
    if (items.length) {
      ev.preventDefault();
      store.selectedId = items[0].id;
      render();
    }
  } else if (ev.key === "G" || ev.key === "End") {
    const items = getFilteredItems();
    if (items.length) {
      ev.preventDefault();
      store.selectedId = items[items.length - 1].id;
      render();
    }
  } else if (ev.key >= "1" && ev.key <= "5") {
    const tabs = ["all", "active", "pending", "completed", "failed"];
    const nextTab = tabs[Number(ev.key) - 1];
    if (nextTab) {
      ev.preventDefault();
      selectTab(nextTab);
    }
  } else if (ev.key === "[") {
    ev.preventDefault();
    store.sidebarOpen = !store.sidebarOpen;
    applyLayoutClasses();
  } else if (ev.key === "i") {
    ev.preventDefault();
    store.inspectorOpen = !store.inspectorOpen;
    applyLayoutClasses();
  } else if (ev.key === "Enter") {
    if (store.selectedId) {
      store.inspectorOpen = true;
      applyLayoutClasses();
    }
  } else if (ev.key === "p") {
    const items = getFilteredItems();
    const cur = items.find(function (d) { return d.id === store.selectedId; });
    if (cur) {
      const avail = availableActions(cur.status);
      if (avail.primary === ACTIONS.pause || avail.primary === ACTIONS.resume) {
        ev.preventDefault();
        runAction(cur.id, avail.primary);
      }
    }
  } else if (ev.key === "c") {
    const items = getFilteredItems();
    const cur = items.find(function (d) { return d.id === store.selectedId; });
    if (cur) {
      ev.preventDefault();
      runAction(cur.id, ACTIONS.cancel);
    }
  } else if (ev.key === "r") {
    const items = getFilteredItems();
    const cur = items.find(function (d) { return d.id === store.selectedId; });
    if (cur) {
      ev.preventDefault();
      runAction(cur.id, ACTIONS.retry);
    }
  } else if (ev.key === "d" || ev.key === "Delete") {
    const items = getFilteredItems();
    const cur = items.find(function (d) { return d.id === store.selectedId; });
    if (cur) {
      ev.preventDefault();
      openDeleteDialog(cur);
    }
  } else if ((ev.key === "n" && !ev.ctrlKey && !ev.metaKey) || ((ev.ctrlKey || ev.metaKey) && ev.key.toLowerCase() === "n")) {
    ev.preventDefault();
    openAddDialog();
  }
});

window.addEventListener("resize", applyLayoutClasses);

if (isNarrow()) {
  store.sidebarOpen = false;
  store.inspectorOpen = false;
}
applyLayoutClasses();
loadSnapshot();
loadThemes();
connectSSE();
