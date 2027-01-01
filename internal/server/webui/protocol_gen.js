export const API_PREFIX = "/api/v1";

export const ROUTES = Object.freeze({
  classify: "classify",
  clear: "clear",
  config: "config",
  downloads: "downloads",
  events: "events",
  health: "health",
  healthRefresh: "health/refresh",
  hooks: "hooks",
  notificationsStream: "notifications/stream",
  probe: "probe",
  probeDirect: "probe-direct",
  probePlaylist: "probe-playlist",
  retryAll: "retry-all",
  rules: "rules",
  schedules: "schedules",
  shutdown: "shutdown",
  snapshot: "snapshot",
  themes: "themes",
  ytdlpUpdate: "ytdlp/update",
});

export const ACTIONS = Object.freeze({
  cancel: "cancel",
  delete: "delete",
  pause: "pause",
  priority: "priority",
  resume: "resume",
  retry: "retry",
  speedLimit: "speed-limit",
});

export const CLEAR_SCOPES = Object.freeze({
  all: "all",
  completed: "completed",
  failed: "failed",
});

export const SSE_EVENTS = Object.freeze({
  configUpdated: "config.updated",
  healthUpdated: "health.updated",
  jobAdded: "job.added",
  jobLog: "job.log",
  jobRemoved: "job.removed",
  jobUpdated: "job.updated",
  notification: "notification",
  snapshot: "snapshot",
  statsUpdated: "stats.updated",
});

export function downloadActionPath(id, action) {
  return `/${ROUTES.downloads}/${encodeURIComponent(id)}/${action}`;
}
