import { useEffect, useState } from "react";

/** Minutes without a key press, click, touch or scroll before a warning; the
 * sign-out follows one minute later. Shared hospital computers must not stay
 * signed in to patient data (GAP-REGISTER G-072). */
export const IDLE_MINUTES = Number(import.meta.env.VITE_IDLE_MINUTES ?? 15) || 15;

/** Returns seconds left before sign-out while the warning shows, else null. Calls onTimeout once. */
export function useIdle(active: boolean, onTimeout: () => void, minutes = IDLE_MINUTES): [number | null, () => void] {
  const [last, setLast] = useState(() => Date.now());
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    if (!active) return;
    const bump = () => setLast(Date.now());
    const events = ["keydown", "pointerdown", "touchstart", "wheel"] as const;
    events.forEach((e) => window.addEventListener(e, bump, { passive: true }));
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => { events.forEach((e) => window.removeEventListener(e, bump)); clearInterval(t); };
  }, [active]);
  const idle = (now - last) / 1000;
  const warnAt = minutes * 60 - 60;
  useEffect(() => {
    if (active && idle >= minutes * 60) onTimeout();
  }, [active, idle, minutes, onTimeout]);
  return [active && idle >= warnAt ? Math.max(0, Math.ceil(minutes * 60 - idle)) : null, () => setLast(Date.now())];
}
