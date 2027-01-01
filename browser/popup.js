const HOST_NAME = "dev.amarjyoti.dlbits";

const form = document.getElementById("addForm");
const urlInput = document.getElementById("urlInput");
const engineSelect = document.getElementById("engineSelect");
const statusEl = document.getElementById("status");

form.addEventListener("submit", (ev) => {
  ev.preventDefault();
  const url = urlInput.value.trim();
  if (!url) return;
  statusEl.textContent = "Sending...";
  chrome.runtime.sendNativeMessage(HOST_NAME, { url, engine: engineSelect.value }, (response) => {
    const err = chrome.runtime.lastError;
    if (err || !response || response.ok === false) {
      statusEl.textContent = err ? err.message : ((response && response.error) || "Failed");
      return;
    }
    urlInput.value = "";
    statusEl.textContent = "Added to DlBits";
  });
});
