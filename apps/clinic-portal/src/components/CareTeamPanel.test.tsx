import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { CareTeamPanel } from "./CareTeamPanel";
import { AccessSetting } from "./AccessSetting";
import { api, demoSession } from "../api/client";

describe("need-to-know access (G-075)", () => {
  afterEach(cleanup);

  it("a clinic admin picks who looks after a patient", async () => {
    const s = demoSession("clinic_admin");
    render(<CareTeamPanel session={s} patientId="p-care-1" />);
    const box = await screen.findByLabelText("Dr. Priya Raman");
    fireEvent.click(box);
    fireEvent.click(screen.getByText("Save care team"));
    await waitFor(() => expect(screen.getByRole("status").textContent).toMatch(/saved/));
    const team = await api.careTeam(s, "p-care-1");
    expect(team.clinicians.find((c) => c.name === "Dr. Priya Raman")?.assigned).toBe(true);
  });

  it("clinicians see the care team but cannot change it", async () => {
    render(<CareTeamPanel session={demoSession("clinician")} patientId="p-care-2" />);
    const box = await screen.findByLabelText("Dr. Priya Raman");
    expect((box as HTMLInputElement).disabled).toBe(true);
    expect(screen.queryByText("Save care team")).toBeNull();
  });

  it("the switch is the clinic admin's, with a warning", async () => {
    const { vi } = await import("vitest");
    const confirm = await import("../lib/confirm");
    vi.spyOn(confirm, "confirmAction").mockResolvedValue(true);
    const s = demoSession("clinic_admin");
    render(<AccessSetting session={s} />);
    fireEvent.click((await screen.findAllByText("Switch on"))[0]);
    await waitFor(() => expect(screen.getByRole("status").textContent).toMatch(/only their assigned patients/));
    expect(await api.clinicAccess(s)).toBe(true);
    await api.setClinicAccess(s, false);
    fireEvent.click(screen.getAllByText("Switch on")[0]);
    await waitFor(() => expect(screen.getByRole("status").textContent).toMatch(/required of all staff|only their assigned/));
    vi.restoreAllMocks();
  });

  it("shows a failed switch as an error, not as done", async () => {
    const { vi } = await import("vitest");
    const confirm = await import("../lib/confirm");
    vi.spyOn(confirm, "confirmAction").mockResolvedValue(true);
    vi.spyOn(api, "setClinicSecurity").mockRejectedValue(new Error("Only a clinic administrator can change this."));
    render(<AccessSetting session={demoSession("clinic_admin")} />);
    fireEvent.click((await screen.findAllByText("Switch on"))[0]);
    const err = await screen.findByRole("alert");
    expect(err.className).toContain("err");
    expect(err.textContent).toContain("Only a clinic administrator");
    vi.restoreAllMocks();
  });
});
