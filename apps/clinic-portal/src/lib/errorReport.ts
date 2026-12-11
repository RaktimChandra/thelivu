// Error reports from staff browsers (GAP G-083). When the portal breaks for a
// clinic, the owner sees it on the "App errors" page instead of waiting for a
// phone call. Reports carry no identity: no token is sent, the page is named
// without its query (which can hold a set-password token), and the server scrubs
// the text again. Identical errors are counted; at most 30 kinds wait at a time.
import { API } from "../api/client";
import { PORTAL_VERSION } from "./version";

type Item = { message: string; place: string; count: number };
const MAX_KINDS = 30;
let pending = new Map<string, Item>();
let timer: ReturnType<typeof setTimeout> | null = null;
let sent = 0;

/** The page, without any query or token. */
export function placeNow(loc: Pick<Location, "pathname" | "hash"> = window.location): string {
  const route = loc.hash.replace(/^#/, "").split("?")[0] || "/";
  return route.slice(0, 200);
}

/** Records one error; it goes out a few seconds later with any others. */
export function reportError(err: unknown, where = placeNow()): void {
  const e = err as { name?: string; message?: string } | null;
  const text = e && typeof e === "object" && "message" in e ? `${e.name ?? "Error"}: ${e.message}` : String(err);
  const message = text.replace(/\s+/g, " ").trim().slice(0, 500);
  if (!message) return;
  const key = `${where}\n${message}`;
  const known = pending.get(key);
  if (known) known.count++;
  else if (pending.size < MAX_KINDS) pending.set(key, { message, place: where, count: 1 });
  if (!timer) timer = setTimeout(flush, 5000);
}

/** Sends what is waiting. A failed send is dropped: reports must never get in the way. */
export function flush(): Promise<void> {
  if (timer) { clearTimeout(timer); timer = null; }
  if (pending.size === 0 || sent >= 20) { pending.clear(); return Promise.resolve(); }   // 20 sends per page load at most
  const errors = [...pending.values()];
  pending = new Map();
  sent++;
  const platform = (navigator.userAgent.match(/(Firefox|Edg|Chrome|Safari)\/\d+/)?.[0] ?? "browser").slice(0, 40);
  return fetch(API + "/v1/client-errors", {
    method: "POST", keepalive: true,
    headers: { "Content-Type": "application/json", "X-Thelivu-Portal": PORTAL_VERSION },
    body: JSON.stringify({ source: "portal", platform, errors }),
  }).then(() => undefined, () => undefined);
}

/** Turns on reporting for uncaught errors and failed promises; not in the demo build, which has no server. */
export function installErrorReporting(win: Window = window): void {
  if (import.meta.env.VITE_DEMO_ONLY === "1") return;
  win.addEventListener("error", (ev) => reportError(ev.error ?? ev.message));
  win.addEventListener("unhandledrejection", (ev) => reportError(ev.reason));
  win.addEventListener("pagehide", () => { void flush(); });
}

/** For tests. */
export function _resetErrorReports(): void { pending = new Map(); sent = 0; if (timer) clearTimeout(timer); timer = null; }
export function _pendingErrorReports(): Item[] { return [...pending.values()]; }
