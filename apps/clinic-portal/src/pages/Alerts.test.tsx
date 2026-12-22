import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor, act } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import Alerts, { alertWhere } from "./Alerts";
import { api, demoSession } from "../api/client";
import type { Alert } from "../api/types";

const alert = (id: number): Alert => ({ id, patient_id: "p" + id, display_name: "Patient " + id, kind: "not_well", context: "", created_at: new Date().toISOString(), escalation_level: 0 } as Alert);

describe("Alerts page", () => {
  afterEach(() => { cleanup(); vi.restoreAllMocks(); vi.useRealTimers(); });

  it("pages through many open alerts (G-078)", async () => {
    const spy = vi.spyOn(api, "alertPage").mockImplementation(async (_s, before = 0) =>
      before ? { alerts: [alert(1)], open_total: 3 } : { alerts: [alert(3), alert(2)], open_total: 3 });
    render(<MemoryRouter><Alerts session={demoSession("clinician")} /></MemoryRouter>);
    await waitFor(() => expect(screen.getByText("Showing 2 of 3 open alerts.")).toBeTruthy());
    fireEvent.click(screen.getByText("Show older"));
    await waitFor(() => expect(screen.getByText("Patient 1")).toBeTruthy());
    expect(spy).toHaveBeenLastCalledWith(expect.anything(), 2);
    expect(screen.queryByText("Show older")).toBeNull();
  });

  it("checks for new alerts every minute (G-096)", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    let n = 0;
    vi.spyOn(api, "alertPage").mockImplementation(async () => (++n === 1 ? { alerts: [], open_total: 0 } : { alerts: [alert(9)], open_total: 1 }));
    render(<MemoryRouter><Alerts session={demoSession("clinician")} /></MemoryRouter>);
    await waitFor(() => expect(screen.getByText("No open alerts.")).toBeTruthy());
    await act(async () => { vi.advanceTimersByTime(61_000); });
    await waitFor(() => expect(screen.getByText("Patient 9")).toBeTruthy());
  });
});

describe("where in the app", () => {
  it("says where the patient was in words, not codes", () => {
    expect(alertWhere("game:d1_watch_the_door")).toBe('During "Watch the Door, Listen for Your Name"');
    expect(alertWhere("home")).toBe("Home screen");
    expect(alertWhere("rest")).toBe("Break between games");
    expect(alertWhere("game:x_unknown")).toBe('During "x_unknown"');
    expect(alertWhere("last played 2026-12-20")).toBe("last played 2026-12-20");
    expect(alertWhere("")).toBe("–");
  });
});
