import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { readFileSync } from "node:fs";
import { demoSession } from "../api/client";
import Help from "./Help";
import Audit from "./Audit";
import { moduleLines } from "./ProgressReport";

afterEach(cleanup);

describe("Help", () => {
  it("is the same text as the guides in docs/, so the two never drift apart", () => {
    const pairs: [string, string][] = [["src/help/clinician-guide.md", "../../docs/guides/CLINICIAN-GUIDE.md"],
      ["src/help/whats-new.md", "../../docs/release-notes/CLINIC-RELEASE-NOTES.md"]];
    for (const [copy, original] of pairs) expect(readFileSync(copy, "utf8")).toBe(readFileSync(original, "utf8"));
  });
  it("shows the quick guide, what's new and who to ask", async () => {
    render(<Help session={demoSession()} />);
    expect(await screen.findByText(/Thelivu clinician quick guide/)).toBeTruthy();
    fireEvent.click(screen.getByRole("tab", { name: "What's new" }));
    expect(await screen.findByText(/Progress report to print\./)).toBeTruthy();
    fireEvent.click(screen.getByRole("tab", { name: "Who to ask" }));
    expect(screen.getByText(/A patient is unwell or at risk:/)).toBeTruthy();
  });
});

describe("Owner access review", () => {
  it("shows a clinic admin each time the owner opened a patient's record", async () => {
    render(<Audit session={demoSession()} />);
    const card = await screen.findByRole("region", { name: "Service owner's access to patient records" });
    expect(card.textContent).toContain("Karthik");
    expect(card.textContent).toContain("progress");
    cleanup();
    render(<Audit session={demoSession("platform_admin")} />);
    const own = await screen.findByRole("region", { name: "Service owner's access to patient records" });
    expect(own.textContent).toContain("Patient records you opened");
    expect(own.textContent).toMatch(/Patient P-[0-9A-F]{8}/); // the owner sees pseudonyms
  });
});

describe("Progress report", () => {
  it("gives each game's first and last level and accuracy in the period", () => {
    const lines = moduleLines({ patient_id: "p", days: [], modules: [
      { day: "2026-12-02", module_id: "d1_catch_your_bus", level_max: 3, level_end: 3, accuracy: 0.71, rt_median_ms: 900, trials: 40 },
      { day: "2026-12-01", module_id: "d1_catch_your_bus", level_max: 2, level_end: 2, accuracy: 0.66, rt_median_ms: 1000, trials: 40 },
      { day: "2026-12-05", module_id: "d1_catch_your_bus", level_max: 4, level_end: 4, accuracy: 0.78, rt_median_ms: 800, trials: 40 },
    ] });
    expect(lines).toEqual([{ id: "d1_catch_your_bus", name: "Catch Your Bus", domain: "Attention / vigilance", sessions: 3, trials: 120,
      firstLevel: 2, lastLevel: 4, firstAcc: 0.66, lastAcc: 0.78 }]);
  });
});
