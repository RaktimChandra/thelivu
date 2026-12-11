import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import PerfRuleSetting, { describeRule } from "./PerfRuleSetting";
import { api, demoSession, DEFAULT_PERF_RULE } from "../api/client";

describe("performance-drop rule", () => {
  afterEach(cleanup);
  it("says in words what the numbers do", () => {
    expect(describeRule(DEFAULT_PERF_RULE)).toMatch(/^Off/);
    const on = describeRule({ ...DEFAULT_PERF_RULE, enabled: true, metric: "level", level_drop: 1.5, min_modules: 2 });
    expect(on).toMatch(/at least 2 games, the average difficulty level falls by 1.5 or more, comparing the last 7 days with the 28 days before them/);
    expect(on).not.toMatch(/accuracy/);
  });

  it("starts off and not set up, and saves what the admin enters", async () => {
    const s = demoSession("clinic_admin");
    render(<PerfRuleSetting session={s} />);
    await waitFor(() => expect(screen.getByText(/not set up/)).toBeTruthy());
    fireEvent.click(screen.getByLabelText(/Raise performance-drop alerts/));
    fireEvent.change(screen.getByLabelText(/Recent period/), { target: { value: "14" } });
    fireEvent.click(screen.getByText("Save rule"));
    await waitFor(() => expect(screen.getByRole("status").textContent).toMatch(/checks every hour/));
    const saved = await api.perfRule(s);
    expect(saved.saved).toBe(true);
    expect(saved.rule).toMatchObject({ enabled: true, recent_days: 14 });
  });

  it("refuses an earlier period shorter than the recent one", async () => {
    render(<PerfRuleSetting session={demoSession("clinic_admin")} />);
    await waitFor(() => expect(screen.getByLabelText(/Recent period/)).toBeTruthy());
    fireEvent.change(screen.getByLabelText(/Recent period/), { target: { value: "20" } });
    fireEvent.change(screen.getByLabelText(/Compared with/), { target: { value: "10" } });
    fireEvent.click(screen.getByText("Save rule"));
    await waitFor(() => expect(screen.getByRole("status").textContent).toMatch(/at least as long/));
  });
});
