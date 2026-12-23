// @vitest-environment jsdom
import { describe, expect, it } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import Patients from "./Patients";
import { demoSession } from "../api/client";

describe("Patients page", () => {
  it("lists synthetic patients with today's status", async () => {
    render(<MemoryRouter><Patients session={demoSession()} /></MemoryRouter>);
    await waitFor(() => expect(screen.getByText("Meena")).toBeTruthy());
    expect(screen.getByText("Signed in today")).toBeTruthy();
    expect(screen.getAllByRole("row").length).toBe(13);
  });
});

describe("Owner roster", () => {
  it("shows every clinic's patients, as pseudonyms, with a clinic column and filter", async () => {
    const { fireEvent, cleanup } = await import("@testing-library/react");
    cleanup();
    render(<MemoryRouter><Patients session={demoSession("platform_admin")} /></MemoryRouter>);
    await waitFor(() => expect(screen.getAllByText(/^Patient P-[0-9A-F]{8}$/).length).toBe(20));
    expect(screen.queryByText("Revathi")).toBeNull();
    expect(screen.getAllByRole("row").length).toBe(21);
    expect(screen.getByRole("columnheader", { name: "Clinic" })).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Clinic"), { target: { value: "demo-2" } });
    expect(screen.getAllByRole("row").length).toBe(9);
    expect(screen.queryByText("Meena")).toBeNull();
  });
});

describe("Demo enrolment", () => {
  it("a newly enrolled patient appears in the clinic's list and is not counted as missing", async () => {
    const { api } = await import("../api/client");
    const s = demoSession();
    const { thelivu_id } = await api.enrol(s, { display_name: "Nila", date_of_birth: "1992-05-06", sex: "female", language: "ta", study_arm: "control", pin: "73914" } as never);
    const rows = await api.patients(s);
    const row = rows.find((r) => r.thelivu_id === thelivu_id);
    expect(row?.clinic_id).toBe("demo");
    expect(row?.enrolled_at).toBeTruthy();
  });
});

describe("Very large roster", () => {
  it("past one page, the figures come from the server and count everyone (G-079)", async () => {
    const { cleanup } = await import("@testing-library/react");
    const { vi } = await import("vitest");
    cleanup();
    const client = await import("../api/client");
    const s = demoSession();
    const page = (await client.api.roster(s)).patients.slice(0, 3);
    const spy = vi.spyOn(client.api, "roster").mockResolvedValue({
      patients: page, total: 5400,
      counts: { total: 5400, active: 5000, signed_in_today: 3100, not_seen_3: 420, open_alerts: 17 },
    });
    render(<MemoryRouter><Patients session={s} /></MemoryRouter>);
    await waitFor(() => expect(screen.getByText("3100 / 5000")).toBeTruthy());
    expect(screen.getByText("420")).toBeTruthy();
    expect(screen.getByText("17")).toBeTruthy();
    expect(screen.getByRole("status").textContent).toMatch(/count all of them/);
    spy.mockRestore();
  });
});

describe("Patient page for someone you cannot see", () => {
  it("says the patient was not found, with a way back, instead of a raw error", async () => {
    const { vi } = await import("vitest");
    const { cleanup } = await import("@testing-library/react");
    const { Route, Routes } = await import("react-router");
    const { api, ApiError } = await import("../api/client");
    const PatientDetail = (await import("./PatientDetail")).default;
    cleanup();
    const spy = vi.spyOn(api, "progress").mockRejectedValue(new ApiError(404, "not found"));
    render(<MemoryRouter initialEntries={["/patients/other-clinic"]}><Routes>
      <Route path="/patients/:id" element={<PatientDetail session={demoSession()} />} /></Routes></MemoryRouter>);
    expect(await screen.findByRole("heading", { name: "Patient not found" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Back to patients" }).getAttribute("href")).toBe("/patients");
    expect(screen.queryByText(/Could not load/)).toBeNull();
    spy.mockRestore();
  });
});
