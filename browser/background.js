const HOST_NAME = "dev.amarjyoti.dlbits";

chrome.runtime.onInstalled.addListener(() => {
  chrome.contextMenus.removeAll(() => {
    void chrome.runtime.lastError;
    chrome.contextMenus.create({
      id: "dlbits-download-link",
      title: "Download with DlBits",
      contexts: ["link", "video", "audio", "image"]
    }, () => {
      void chrome.runtime.lastError;
    });
  });
});

chrome.contextMenus.onClicked.addListener((info) => {
  const url = info.linkUrl || info.srcUrl || info.pageUrl;
  if (!url) return;
  chrome.runtime.sendNativeMessage(HOST_NAME, { url, engine: "auto" }, (response) => {
    const err = chrome.runtime.lastError;
    if (err || !response || response.ok === false) {
      const reason = err
        ? err.message
        : (response && response.error) || "no response from daemon";
      chrome.action.setBadgeText({ text: "!" });
      chrome.action.setBadgeBackgroundColor({ color: "#b91c1c" });
      chrome.action.setTitle({ title: "DlBits: " + reason });
      return;
    }
    chrome.action.setBadgeText({ text: "OK" });
    chrome.action.setBadgeBackgroundColor({ color: "#15803d" });
    chrome.action.setTitle({ title: "DlBits: added" });
    setTimeout(() => {
      chrome.action.setBadgeText({ text: "" });
      chrome.action.setTitle({ title: "DlBits" });
    }, 2500);
  });
});
