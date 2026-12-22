// jsdom has no ResizeObserver; Recharts' ResponsiveContainer needs one. A test only
// needs the chart to mount, not to measure, so an observer that never fires is
// enough. Without it the chart throws after a test ends and fails the whole run.
if (typeof globalThis.ResizeObserver === "undefined") {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
}
