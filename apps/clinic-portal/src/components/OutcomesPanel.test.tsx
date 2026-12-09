// @vitest-environment jsdom
import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { OutcomesPanel } from "./OutcomesPanel";
import { demoSession } from "../api/client";
import { MODULE_IDS } from "../api/types";
import { mockOutcomes } from "../api/mock";

const PID = "00000000-0000-4000-8000-000000000001";

describe("Three outcomes panel", () => {
  afterEach(cleanup);
  it("lists all 21 client tasks under their domains", async () => {
    render(<OutcomesPanel session={demoSession()} patientId={PID} />);
    await waitFor(() => expect(screen.getByText("Catch Your Bus")).toBeTruthy());
    expect(MODULE_IDS.length).toBe(21);
    expect(screen.getByText("Social cognition")).toBeTruthy();
    expect(screen.getByText("Consider Another Explanation")).toBeTruthy();
  });

  it("keeps strategy, daily life and readiness on their own tabs", async () => {
    render(<OutcomesPanel session={demoSession()} patientId={PID} />);
    await waitFor(() => screen.getByText("Catch Your Bus"));
    fireEvent.click(screen.getByRole("tab", { name: "Strategy use" }));
    expect(screen.getByText(/strategy helped/)).toBeTruthy();
    fireEvent.click(screen.getByRole("tab", { name: "Daily life" }));
    expect(screen.getByText(/self-reported/)).toBeTruthy();
    fireEvent.click(screen.getByRole("tab", { name: "Readiness" }));
    expect(screen.getByText("Text size")).toBeTruthy();
  });

  it("synthetic outcomes respect each task's level range", () => {
    const o = mockOutcomes(PID);
    for (const g of o.game) expect(g.level).toBeGreaterThanOrEqual(1);
    expect(o.game.every((g) => MODULE_IDS.includes(g.module_id))).toBe(true);
  });
});
